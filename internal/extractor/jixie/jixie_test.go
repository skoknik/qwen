package jixie

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://scripts.jixie.media/video/jx_8899")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://jixie.media/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Regional News","duration":160,"streams":[{"url":"https://cdn.jixie.media/jx_8899.m3u8","type":"hls"}]}`
	info, err := ParseVideoJSON(raw, "jx_8899", "https://scripts.jixie.media/video/jx_8899")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Regional News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://jixie.media"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
