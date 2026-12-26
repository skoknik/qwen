package myvidster

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.myvidster.com/video/123456/demo-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.myvidster.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="MyVidster Demo"><source src="https://cdn.example.invalid/v/123456.mp4" type="video/mp4">`
	info, err := ParsePage(page, "123456", "https://www.myvidster.com/video/123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "MyVidster Demo" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.myvidster.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
