package zan

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.zan-live.com/live/play/1234/5678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.zan-live.com/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLiveJSON(t *testing.T) {
	raw := `{"title":"Arena Concert","duration":6400,"hls_url":"https://cdn.zan-live.com/5678.m3u8"}`
	info, err := ParseLiveJSON(raw, "5678", "https://www.zan-live.com/live/play/1234/5678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Arena Concert" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLiveJSON(`{}`, "x", "https://www.zan-live.com"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
