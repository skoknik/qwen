package erocast

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://erocast.me/track/2026/sample-audio")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://erocast.me/discover")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Audio Story"><audio src="https://cdn.example.invalid/track2026.m4a"></audio>`
	info, err := ParsePage(page, "2026", "https://erocast.me/track/2026/sample-audio")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Audio Story" || len(info.Formats) != 1 || info.Formats[0].Ext != "m4a" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://erocast.me"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
