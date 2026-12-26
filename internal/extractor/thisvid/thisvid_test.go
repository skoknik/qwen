package thisvid

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://thisvid.com/videos/sample-video-clip/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://thisvid.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample ThisVid Clip"><source src="https://cdn.example.invalid/clip.mp4">`
	info, err := ParsePage(page, "sample-video-clip", "https://thisvid.com/videos/sample-video-clip/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample ThisVid Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://thisvid.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
