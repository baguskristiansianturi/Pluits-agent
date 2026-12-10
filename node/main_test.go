package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)
func TestJournalChainAndReload(t *testing.T){
	path:=filepath.Join(t.TempDir(),"node.journal")
	n,err:=openNode(path,"test-secret",nil);if err!=nil{t.Fatal(err)}
	first,err:=n.append("note",json.RawMessage(`{"message":"hello"}`));if err!=nil{t.Fatal(err)}
	second,err:=n.append("note",json.RawMessage(`{"message":"world"}`));if err!=nil{t.Fatal(err)}
	if second.Sequence!=2||second.Previous!=first.Hash{t.Fatal("hash chain linkage incorrect")}
	n.file.Close()
	reloaded,err:=openNode(path,"test-secret",nil);if err!=nil{t.Fatal(err)}
	defer reloaded.file.Close()
	if len(reloaded.snapshot())!=2{t.Fatalf("expected 2 records, got %d",len(reloaded.snapshot()))}
}
func TestRejectTamperedRecord(t *testing.T){
	path:=filepath.Join(t.TempDir(),"node.journal")
	n,err:=openNode(path,"test-secret",nil);if err!=nil{t.Fatal(err)}
	r,err:=n.append("note",json.RawMessage(`{"ok":true}`));if err!=nil{t.Fatal(err)}
	n.file.Close()
	r.Data=json.RawMessage(`{"ok":false}`)
	r.Hash="tampered-hash"
	n2,err:=openNode(path,"test-secret",nil);if err!=nil{t.Fatal(err)};defer n2.file.Close()
	if err:=n2.accept(r);err==nil{t.Fatal("expected conflict/tamper rejection")}
}
