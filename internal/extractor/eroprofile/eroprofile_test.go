package eroprofile

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.eroprofile.com/m/videos/view/sample-video-99")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.eroprofile.com/m/home")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Profile Video"><source src="https://cdn.example.invalid/99.mp4">`
	info, err := ParsePage(page, "sample-video-99", "https://www.eroprofile.com/m/videos/view/sample-video-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Profile Video" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.eroprofile.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
