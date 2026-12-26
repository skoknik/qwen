package nubilesporn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://nubiles-porn.com/video/watch/165263/sample-trailer")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://nubiles-porn.com/models")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Trailer"><source src="https://cdn.example.invalid/165263.mp4">`
	info, err := ParsePage(page, "165263", "https://nubiles-porn.com/video/watch/165263/sample-trailer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Trailer" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://nubiles-porn.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
