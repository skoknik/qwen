package slutload

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.slutload.com/video/sample-title/abc12345/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.slutload.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Archive Video"><source src="https://cdn.example.invalid/abc12345.mp4">`
	info, err := ParsePage(page, "abc12345", "https://www.slutload.com/video/sample-title/abc12345/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Archive Video" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.slutload.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
