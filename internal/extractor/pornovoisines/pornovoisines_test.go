package pornovoisines

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pornovoisines.com/video/1295/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.pornovoisines.com/contact/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample French Clip"><source src="https://cdn.example.invalid/1295.mp4">`
	info, err := ParsePage(page, "1295", "https://www.pornovoisines.com/video/1295/sample-clip/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample French Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.pornovoisines.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
