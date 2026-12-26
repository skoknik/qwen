package wevidi

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wevidi.net/v/demo123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.wevidi.net/help")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="WeVidi Short"><video src="https://cdn.example.invalid/demo123.mp4"></video>`
	info, err := ParsePage(page, "demo123", "https://www.wevidi.net/v/demo123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "WeVidi Short" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.wevidi.net"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
