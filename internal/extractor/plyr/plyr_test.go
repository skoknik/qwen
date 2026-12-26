package plyr

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://plyr.io/embed/demo123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://plyr.io/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEmbedHTML(t *testing.T) {
	html := `<video class="plyr"><source src="https://cdn.plyr.io/static/demo/View_From_A_Blue_Moon_Trailer-1080p.mp4"></video>`
	info, err := ParseEmbedHTML(html, "demo123", "https://plyr.io/embed/demo123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Ext != "mp4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEmbedHTML(`<div></div>`, "x", "https://plyr.io"); err == nil {
		t.Fatal("expected error for missing source")
	}
}
