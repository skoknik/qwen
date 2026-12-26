package genericembeds

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://embed.html5player.local/embed/vid99")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://embed.html5player.local/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEmbedHTML(t *testing.T) {
	html := `<video><source src="https://cdn.example.com/stream.m3u8"></video>`
	info, err := ParseEmbedHTML(html, "vid99", "https://embed.html5player.local/embed/vid99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Ext != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEmbedHTML(`<div>empty</div>`, "x", "https://example.com"); err == nil {
		t.Fatal("expected error for missing embed")
	}
}
