package nonktube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nonktube.com/video/148811/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.nonktube.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Nonk Clip"><source src="https://cdn.example.invalid/148811.mp4">`
	info, err := ParsePage(page, "148811", "https://www.nonktube.com/video/148811/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Nonk Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.nonktube.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
