package behindkink

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.behindkink.com/2026/01/05/sample-episode/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.behindkink.com/about/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Episode"><source src="https://cdn.example.invalid/ep.mp4">`
	info, err := ParsePage(page, "sample-episode", "https://www.behindkink.com/2026/01/05/sample-episode/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Episode" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.behindkink.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
