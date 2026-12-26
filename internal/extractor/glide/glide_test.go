package glide

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://share.glide.me/UZF8zlmuQ4")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://share.glide.me/a/b")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseShareHTML(t *testing.T) {
	html := `<title>Hello from Glide</title><video><source src="https://cdn.glide.me/msg.mp4"></video>`
	info, err := ParseShareHTML(html, "UZF8zlmuQ4", "https://share.glide.me/UZF8zlmuQ4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Hello from Glide" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseShareHTML(`<div></div>`, "x", "https://share.glide.me"); err == nil {
		t.Fatal("expected error for missing video")
	}
}
