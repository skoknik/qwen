package sovietscloset

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://sovietscloset.com/video/1337")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://sovietscloset.com/games")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<title>Stream Archive #1337</title><video><source src="https://cdn.example.invalid/vod/1337.m3u8"></video>`
	info, err := ParsePage(page, "1337", "https://sovietscloset.com/video/1337")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Stream Archive #1337" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://sovietscloset.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
