package sunporno

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sunporno.com/videos/807778/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.sunporno.com/tags/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Sun Clip"><source src="https://cdn.example.invalid/807778.mp4">`
	info, err := ParsePage(page, "807778", "https://www.sunporno.com/videos/807778/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Sun Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.sunporno.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
