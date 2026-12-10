package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"pluits-node/contentbridge"
)
func main(){
	input:=flag.String("input","","Blogger Atom or WordPress WXR XML file")
	format:=flag.String("format","auto","auto, blogger, or wordpress")
	out:=flag.String("out","./content/imported","output directory")
	flag.Parse()
	if *input==""{fmt.Fprintln(os.Stderr,"usage: content-import -input export.xml [-format auto|blogger|wordpress]");os.Exit(2)}
	articles,err:=contentbridge.ImportFile(*input,*format);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
	if err=os.MkdirAll(*out,0700);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
	manifest:=filepath.Join(*out,"manifest.json")
	f,err:=os.Create(manifest);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
	enc:=json.NewEncoder(f);enc.SetIndent("","  ");err=enc.Encode(articles);closeErr:=f.Close();if err==nil{err=closeErr};if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
	fmt.Printf("Imported %d published entries into %s\n",len(articles),manifest)
}
