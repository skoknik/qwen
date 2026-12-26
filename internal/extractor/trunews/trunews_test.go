package trunews

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.trunews.com/stream/daily-global-briefing")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.trunews.com/donate")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"id":"tn88","title":"Daily Global Briefing","duration":3400,"hls":"https://cdn.trunews.com/tn88.m3u8"}`
	info, err := ParseStreamJSON(raw, "daily-global-briefing", "https://www.trunews.com/stream/daily-global-briefing")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tn88" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://www.trunews.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
