package jstream

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://ssl-cache.stream.ne.jp/www50/eqd123/media_456")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://stream.ne.jp/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Corporate Webinar","duration":1850,"hls":"https://cdn.stream.ne.jp/media_456.m3u8"}`
	info, err := ParseMediaJSON(raw, "media_456", "https://ssl-cache.stream.ne.jp/www50/eqd123/media_456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Corporate Webinar" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://stream.ne.jp"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
