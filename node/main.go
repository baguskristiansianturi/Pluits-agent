package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Record struct {
	Sequence uint64 `json:"sequence"`
	Previous string `json:"previous"`
	Timestamp time.Time `json:"timestamp"`
	Type string `json:"type"`
	Data json.RawMessage `json:"data"`
	Hash string `json:"hash"`
}
type Node struct {
	mu sync.RWMutex
	file *os.File
	records []Record
	key string
	peers []string
	client *http.Client
}
func openNode(path,key string,peers []string)(*Node,error){
	if key=="" { return nil,errors.New("PLUITS_NODE_KEY is required (use a long random secret)") }
	if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{return nil,err}
	f,err:=os.OpenFile(path,os.O_CREATE|os.O_RDWR|os.O_APPEND,0600);if err!=nil{return nil,err}
	n:=&Node{file:f,key:key,peers:peers,client:&http.Client{Timeout:8*time.Second}}
	s:=bufio.NewScanner(f);s.Buffer(make([]byte,4096),2<<20)
	for s.Scan(){var r Record;if err:=json.Unmarshal(s.Bytes(),&r);err!=nil{f.Close();return nil,fmt.Errorf("corrupt journal: %w",err)};if err:=n.verifyNext(r);err!=nil{f.Close();return nil,err};n.records=append(n.records,r)}
	if err:=s.Err();err!=nil{f.Close();return nil,err}
	return n,nil
}
func hashRecord(r Record)string{r.Hash="";b,_:=json.Marshal(r);h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func(n *Node)verifyNext(r Record)error{
	var prev string;var seq uint64
	if len(n.records)>0{last:=n.records[len(n.records)-1];prev=last.Hash;seq=last.Sequence}
	if r.Sequence!=seq+1||r.Previous!=prev||r.Hash!=hashRecord(r){return fmt.Errorf("journal chain invalid at sequence %d",r.Sequence)}
	return nil
}
func(n *Node)append(typ string,data json.RawMessage)(Record,error){
	if strings.TrimSpace(typ)==""||len(data)==0||!json.Valid(data){return Record{},errors.New("type and valid JSON data are required")}
	n.mu.Lock();defer n.mu.Unlock()
	r:=Record{Sequence:uint64(len(n.records)+1),Timestamp:time.Now().UTC(),Type:typ,Data:append(json.RawMessage(nil),data...)}
	if len(n.records)>0{r.Previous=n.records[len(n.records)-1].Hash}
	r.Hash=hashRecord(r);b,err:=json.Marshal(r);if err!=nil{return Record{},err}
	if _,err=n.file.Write(append(b,'\n'));err!=nil{return Record{},err}
	if err=n.file.Sync();err!=nil{return Record{},err}
	n.records=append(n.records,r);return r,nil
}
func(n *Node)accept(r Record)error{
	n.mu.Lock();defer n.mu.Unlock()
	if r.Sequence<=uint64(len(n.records)){if n.records[r.Sequence-1].Hash==r.Hash{return nil};return errors.New("conflicting record at existing sequence")}
	if err:=n.verifyNext(r);err!=nil{return err}
	b,err:=json.Marshal(r);if err!=nil{return err}
	if _,err=n.file.Write(append(b,'\n'));err!=nil{return err};if err=n.file.Sync();err!=nil{return err}
	n.records=append(n.records,r);return nil
}
func(n *Node)snapshot()[]Record{n.mu.RLock();defer n.mu.RUnlock();return append([]Record(nil),n.records...)}
func(n *Node)authorized(w http.ResponseWriter,r *http.Request)bool{if r.Header.Get("X-PLUITS-Node-Key")!=n.key{http.Error(w,"unauthorized",http.StatusUnauthorized);return false};return true}
func(n *Node)handler()http.Handler{
	m:=http.NewServeMux()
	m.HandleFunc("/v1/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");fmt.Fprintf(w,`{"status":"ok","records":%d}\n`,len(n.snapshot()))})
	m.HandleFunc("/v1/records",func(w http.ResponseWriter,r *http.Request){
		if r.Method==http.MethodGet{if !n.authorized(w,r){return};w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(n.snapshot());return}
		if r.Method!=http.MethodPost{http.Error(w,"method not allowed",405);return};if !n.authorized(w,r){return}
		body,err:=io.ReadAll(io.LimitReader(r.Body,2<<20));if err!=nil{http.Error(w,"read failed",400);return}
		var in struct{Type string `json:"type"`;Data json.RawMessage `json:"data"`}
		if err=json.Unmarshal(body,&in);err!=nil{http.Error(w,"invalid JSON",400);return}
		rec,err:=n.append(in.Type,in.Data);if err!=nil{http.Error(w,err.Error(),400);return}
		w.Header().Set("Content-Type","application/json");w.WriteHeader(201);json.NewEncoder(w).Encode(rec)
	})
	m.HandleFunc("/v1/replicate",func(w http.ResponseWriter,r *http.Request){
		if r.Method!=http.MethodPost{http.Error(w,"method not allowed",405);return};if !n.authorized(w,r){return}
		var rec Record;if err:=json.NewDecoder(io.LimitReader(r.Body,2<<20)).Decode(&rec);err!=nil{http.Error(w,"invalid record",400);return}
		if err:=n.accept(rec);err!=nil{http.Error(w,err.Error(),409);return};w.WriteHeader(204)
	})
	return m
}
func(n *Node)syncPeers(){
	for _,peer:=range n.peers{
		peer=strings.TrimRight(strings.TrimSpace(peer),"/");if peer==""{continue}
		for _,rec:=range n.snapshot(){
			b,_:=json.Marshal(rec);req,err:=http.NewRequest(http.MethodPost,peer+"/v1/replicate",bytes.NewReader(b));if err!=nil{break}
			req.Header.Set("Content-Type","application/json");req.Header.Set("X-PLUITS-Node-Key",n.key)
			resp,err:=n.client.Do(req);if err!=nil{log.Printf("peer %s: %v",peer,err);break};io.Copy(io.Discard,io.LimitReader(resp.Body,4096));resp.Body.Close()
			if resp.StatusCode!=204{log.Printf("peer %s rejected sequence %d: HTTP %d",peer,rec.Sequence,resp.StatusCode);break}
		}
	}
}
func main(){
	addr:=flag.String("listen",":8787","HTTP listen address")
	file:=flag.String("data","./data/node.journal","local append-only data journal")
	flag.Parse()
	key:=os.Getenv("PLUITS_NODE_KEY");var peers []string
	if v:=strings.TrimSpace(os.Getenv("PLUITS_NODE_PEERS"));v!=""{peers=strings.Split(v,",")}
	n,err:=openNode(*file,key,peers);if err!=nil{log.Fatal(err)};defer n.file.Close()
	srv:=&http.Server{Addr:*addr,Handler:n.handler(),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:15*time.Second,IdleTimeout:60*time.Second}
	go func(){ticker:=time.NewTicker(15*time.Second);defer ticker.Stop();for range ticker.C{n.syncPeers()}}()
	log.Printf("PLUITS peer node listening on %s; local records=%d peers=%d",*addr,len(n.snapshot()),len(peers))
	log.Fatal(srv.ListenAndServe())
}
