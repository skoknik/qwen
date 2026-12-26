package kukululive

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://live.erinn.biz/live.php?h987654321")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://live.erinn.biz/about.php")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"Evening Stream","channel":"kkl","is_live":true,"hls_url":"https://live.erinn.biz/hls/h987654321.m3u8"}`
	info, err := ParseStreamJSON(raw, "h987654321", "https://live.erinn.biz/live.php?h987654321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Stream" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://live.erinn.biz"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
