package rule34video

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://rule34video.com/videos/3065157/sample-animation/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://rule34video.com/models/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample 3D Loop"><source src="https://cdn.example.invalid/3065157.mp4">`
	info, err := ParsePage(page, "3065157", "https://rule34video.com/videos/3065157/sample-animation/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample 3D Loop" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://rule34video.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
