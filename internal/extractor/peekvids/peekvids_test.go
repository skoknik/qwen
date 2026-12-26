package peekvids

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.peekvids.com/watch?v=abcDEF123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.peekvids.com/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Peek Clip"><video src="https://cdn.example.invalid/abcDEF123.m3u8"></video>`
	info, err := ParsePage(page, "abcDEF123", "https://www.peekvids.com/watch?v=abcDEF123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Peek Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.peekvids.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
