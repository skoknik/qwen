package alphaporno

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.alphaporno.com/videos/sample-clip-101/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.alphaporno.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Clip 101"><video src="https://cdn.example.invalid/101.mp4"></video>`
	info, err := ParsePage(page, "sample-clip-101", "https://www.alphaporno.com/videos/sample-clip-101/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Clip 101" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.alphaporno.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
