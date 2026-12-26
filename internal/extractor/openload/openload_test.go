package openload

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://openload.co/embed/k2H5q8L9mN0")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://openload.co/faq")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta name="og:title" content="Archive Clip.mp4"><span id="streamurl">https://cdn.example.invalid/stream/k2H5q8L9mN0~1</span>`
	info, err := ParsePage(page, "k2H5q8L9mN0", "https://openload.co/embed/k2H5q8L9mN0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Archive Clip.mp4" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://openload.co"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
