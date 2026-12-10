package contentbridge

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

type Article struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Slug string `json:"slug"`
	HTML string `json:"html"`
	Source string `json:"source"`
	SourceURL string `json:"source_url,omitempty"`
	Author string `json:"author,omitempty"`
	Published string `json:"published,omitempty"`
	Updated string `json:"updated,omitempty"`
	Status string `json:"status"`
	Labels []string `json:"labels,omitempty"`
}
type atomFeed struct { Entries []atomEntry `xml:"entry"` }
type atomEntry struct {
	ID string `xml:"id"`
	Title string `xml:"title"`
	Content atomContent `xml:"content"`
	Summary atomContent `xml:"summary"`
	Published string `xml:"published"`
	Updated string `xml:"updated"`
	Authors []struct{Name string `xml:"name"`} `xml:"author"`
	Categories []struct{Term string `xml:"term,attr"`} `xml:"category"`
	Links []struct{Href string `xml:"href,attr"`;Rel string `xml:"rel,attr"`} `xml:"link"`
}
type atomContent struct { Type string `xml:"type,attr"`; Value string `xml:",chardata"` }
type wxr struct { Channel struct { Items []wxrItem `xml:"item"` } `xml:"channel"` }
type wxrItem struct {
	Title string `xml:"title"`
	Link string `xml:"link"`
	Creator string `xml:"creator"`
	PubDate string `xml:"pubDate"`
	Content string `xml:"encoded"`
	PostDate string `xml:"post_date"`
	PostDateGMT string `xml:"post_date_gmt"`
	PostName string `xml:"post_name"`
	PostType string `xml:"post_type"`
	PostStatus string `xml:"status"`
	Categories []struct{Domain string `xml:"domain,attr"`;Name string `xml:",chardata"`} `xml:"category"`
}
var slugBad=regexp.MustCompile(`[^a-z0-9]+`)
func slugify(s string) string { s=strings.ToLower(strings.TrimSpace(s));s=slugBad.ReplaceAllString(s,"-");return strings.Trim(s,"-") }

// Import reads Blogger Atom XML or WordPress WXR XML without network access or third-party libraries.
func Import(r io.Reader, format string) ([]Article,error) {
	data,err:=io.ReadAll(io.LimitReader(r,64<<20));if err!=nil{return nil,err}
	if len(data)==64<<20{return nil,errors.New("import file exceeds 64 MiB safety limit")}
	format=strings.ToLower(strings.TrimSpace(format))
	if format==""||format=="auto" {
		switch {case strings.Contains(string(data),"wordpress.org/export/"):format="wordpress"
		case strings.Contains(string(data),"<feed")||strings.Contains(string(data),":feed"):format="blogger"
		default:return nil,errors.New("cannot detect XML format; use wordpress or blogger")}
	}
	var out []Article
	switch format {
	case "wordpress":
		var doc wxr;if err:=xml.Unmarshal(data,&doc);err!=nil{return nil,fmt.Errorf("parse WordPress WXR: %w",err)}
		for _,it:=range doc.Channel.Items {
			if it.PostType!=""&&it.PostType!="post"&&it.PostType!="page"{continue}
			if it.PostStatus!=""&&it.PostStatus!="publish"{continue}
			title:=strings.TrimSpace(it.Title);if title==""{continue}
			slug:=strings.TrimSpace(it.PostName);if slug==""{slug=slugify(title)}
			date:=strings.TrimSpace(it.PostDate);if date==""{date=strings.TrimSpace(it.PubDate)}
			labels:=[]string{};for _,c:=range it.Categories{if v:=strings.TrimSpace(c.Name);v!=""{labels=append(labels,v)}}
			out=append(out,Article{ID:"wordpress:"+slug,Title:title,Slug:slug,HTML:it.Content,Source:"wordpress-wxr",SourceURL:strings.TrimSpace(it.Link),Author:strings.TrimSpace(it.Creator),Published:date,Status:"imported",Labels:labels})
		}
	case "blogger","atom":
		var doc atomFeed;if err:=xml.Unmarshal(data,&doc);err!=nil{return nil,fmt.Errorf("parse Blogger Atom: %w",err)}
		for _,e:=range doc.Entries {
			title:=strings.TrimSpace(e.Title);if title==""{continue}
			html:=e.Content.Value;if html==""{html=e.Summary.Value}
			link:=e.ID;for _,l:=range e.Links{if l.Rel=="alternate"&&l.Href!=""{link=l.Href;break}}
			slug:=slugify(path.Base(strings.TrimRight(link,"/")));if slug==""||slug=="."{slug=slugify(title)}
			author:="";if len(e.Authors)>0{author=strings.TrimSpace(e.Authors[0].Name)}
			labels:=[]string{};for _,c:=range e.Categories{if v:=strings.TrimSpace(c.Term);v!=""{labels=append(labels,v)}}
			out=append(out,Article{ID:"blogger:"+e.ID,Title:title,Slug:slug,HTML:html,Source:"blogger-atom",SourceURL:link,Author:author,Published:strings.TrimSpace(e.Published),Updated:strings.TrimSpace(e.Updated),Status:"imported",Labels:labels})
		}
	default:return nil,fmt.Errorf("unsupported format %q",format)
	}
	return out,nil
}

// ImportFile is a convenience wrapper for local export files.
func ImportFile(filename,format string)([]Article,error){f,err:=os.Open(filename);if err!=nil{return nil,err};defer f.Close();return Import(f,format)}
// IsPublishedDate reports whether a date parses as a non-zero date. It is a helper for import review, not publication approval.
func IsPublishedDate(v string) bool { if v==""{return false};for _,layout:=range []string{time.RFC3339,time.RFC1123,time.RFC1123Z,"2006-01-02 15:04:05"}{if _,err:=time.Parse(layout,v);err==nil{return true}};return false }
