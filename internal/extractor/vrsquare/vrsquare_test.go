package vrsquare

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://livr.jp/contents/P123456789")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://livr.jp/guide")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"title":"360 VR Concert","duration":1800,"hls_url":"https://cdn.livr.jp/P123456789.m3u8"}`
	info, err := ParseContentJSON(raw, "P123456789", "https://livr.jp/contents/P123456789")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "360 VR Concert" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://livr.jp"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
