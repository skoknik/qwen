package xminus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://x-minus.me/track/4542/acoustic-backing")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://x-minus.me/top")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<h1>Acoustic Backing Track</h1><a href="https://cdn.example.invalid/dl/4542.mp3">Download</a>`
	info, err := ParsePage(page, "4542", "https://x-minus.me/track/4542/acoustic-backing")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Acoustic Backing Track" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://x-minus.me"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
