package threeqsdn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://playout.3qsdn.com/12345678-1234-1234-1234-1234567890ab")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://playout.3qsdn.com/health")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigJSON(t *testing.T) {
	raw := `{"title":"German Stream","sources":{"hls":"https://cdn.3qsdn.com/live.m3u8"}}`
	info, err := ParseConfigJSON(raw, "12345678-1234-1234-1234-1234567890ab", "https://playout.3qsdn.com/12345678-1234-1234-1234-1234567890ab")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "German Stream" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigJSON(`{}`, "x", "https://playout.3qsdn.com"); err == nil {
		t.Fatal("expected error for missing sources")
	}
}
