package siteaudit

import "testing"

func TestStripTags(t *testing.T) {
	got := stripTags(" Bali <strong>Travel</strong> Guide ")
	if got != "Bali Travel Guide" { t.Fatalf("got %q", got) }
}

func TestMetadataPatterns(t *testing.T) {
	html := "<html><head><title>Bali Guide</title><meta name=\"description\" content=\"Explore Bali\"></head><body><h1>Welcome</h1></body></html>"
	title := titleRE.FindStringSubmatch(html)
	if len(title) != 2 || stripTags(title[1]) != "Bali Guide" { t.Fatal("title was not detected") }
	if len(descRE.FindStringSubmatch(html)) != 2 { t.Fatal("description was not detected") }
	if len(h1RE.FindAllStringIndex(html, -1)) != 1 { t.Fatal("H1 count was incorrect") }
}
