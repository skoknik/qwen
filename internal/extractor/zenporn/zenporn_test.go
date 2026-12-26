package zenporn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://zenporn.com/videos/54321/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://zenporn.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Zen Clip"><source src="https://cdn.example.invalid/54321.mp4">`
	info, err := ParsePage(page, "54321", "https://zenporn.com/videos/54321/sample-clip/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Zen Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://zenporn.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
