package sauceplus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sauceplus.com/videos/creator-episode-1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.sauceplus.com/login")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Creator Episode 1","duration":900,"hls_url":"https://cdn.example.invalid/ep1.m3u8"}`
	info, err := ParseVideoJSON(raw, "creator-episode-1", "https://www.sauceplus.com/videos/creator-episode-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Creator Episode 1" || info.Duration != 900 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.sauceplus.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
