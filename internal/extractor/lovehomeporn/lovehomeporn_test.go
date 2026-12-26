package lovehomeporn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://lovehomeporn.com/video/48483/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://lovehomeporn.com/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Home Clip"><video src="https://cdn.example.invalid/48483.mp4"></video>`
	info, err := ParsePage(page, "48483", "https://lovehomeporn.com/video/48483/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Home Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://lovehomeporn.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
