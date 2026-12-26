package murrtube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://murrtube.net/v/abc123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://murrtube.net/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Clip"><video src="https://cdn.example.invalid/media/abc123/index.m3u8"></video>`
	info, err := ParsePage(page, "abc123", "https://murrtube.net/v/abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Clip" || len(info.Formats) != 1 || info.Formats[0].Ext != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://murrtube.net"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
