package pornoxo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pornoxo.com/videos/7564/sample-clip.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.pornoxo.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample XO Clip"><source src="https://cdn.example.invalid/7564.mp4">`
	info, err := ParsePage(page, "7564", "https://www.pornoxo.com/videos/7564/sample-clip.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample XO Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.pornoxo.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
