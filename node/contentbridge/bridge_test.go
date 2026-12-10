package contentbridge

import (
	"strings"
	"testing"
)
func TestImportWordPressWXR(t *testing.T){
	xml:=`<?xml version="1.0"?><rss xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:wp="http://wordpress.org/export/1.2/"><channel><item><title>Bali Beaches</title><link>https://example.test/bali-beaches</link><dc:creator xmlns:dc="http://purl.org/dc/elements/1.1/">Editor</dc:creator><content:encoded><![CDATA[<p>Guide</p>]]></content:encoded><wp:post_name>bali-beaches</wp:post_name><wp:post_type>post</wp:post_type><wp:status>publish</wp:status><category domain="post_tag"><![CDATA[Travel]]></category></item></channel></rss>`
	got,err:=Import(strings.NewReader(xml),"auto");if err!=nil{t.Fatal(err)}
	if len(got)!=1||got[0].Slug!="bali-beaches"||got[0].HTML!="<p>Guide</p>"||got[0].Author!="Editor"{t.Fatalf("unexpected import: %#v",got)}
}
func TestImportBloggerAtom(t *testing.T){
	xml:=`<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><entry><id>tag:blogger.com,1999:blog-1.post-2</id><title>Ubud Guide</title><content type="html">&lt;p&gt;Hello Bali&lt;/p&gt;</content><published>2026-01-01T00:00:00Z</published><author><name>Bagus</name></author><category term="Bali"/></entry></feed>`
	got,err:=Import(strings.NewReader(xml),"blogger");if err!=nil{t.Fatal(err)}
	if len(got)!=1||got[0].HTML!="<p>Hello Bali</p>"||got[0].Author!="Bagus"||got[0].Labels[0]!="Bali"{t.Fatalf("unexpected import: %#v",got)}
}
func TestSkipDraftsAndUnsupportedTypes(t *testing.T){
	xml:=`<rss xmlns:wp="http://wordpress.org/export/1.2/"><channel><item><title>Draft</title><wp:post_type>post</wp:post_type><wp:status>draft</wp:status></item><item><title>Product</title><wp:post_type>product</wp:post_type><wp:status>publish</wp:status></item></channel></rss>`
	got,err:=Import(strings.NewReader(xml),"wordpress");if err!=nil{t.Fatal(err)};if len(got)!=0{t.Fatalf("expected no public content, got %d",len(got))}
}
