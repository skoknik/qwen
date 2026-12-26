package toypics

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videos.toypics.net/view/514/sample-video/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://videos.toypics.net/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Video"><source src="https://cdn.example.invalid/514.mp4" type="video/mp4">`
	info, err := ParsePage(page, "514", "https://videos.toypics.net/view/514/sample-video/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Video" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://videos.toypics.net"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
