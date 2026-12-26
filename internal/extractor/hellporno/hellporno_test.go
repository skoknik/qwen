package hellporno

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://hellporno.com/videos/sample-clip-55/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://hellporno.com/tags/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Clip 55"><source src="https://cdn.example.invalid/55.mp4">`
	info, err := ParsePage(page, "sample-clip-55", "https://hellporno.com/videos/sample-clip-55/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Clip 55" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://hellporno.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
