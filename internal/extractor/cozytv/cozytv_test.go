package cozytv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cozy.tv/studio/replays/2025-03-01_1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://cozy.tv/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseReplayJSON(t *testing.T) {
	raw := `{"title":"Evening Stream","duration":7200,"hls":"https://cdn.cozy.tv/studio/2025-03-01_1.m3u8"}`
	info, err := ParseReplayJSON(raw, "studio", "2025-03-01_1", "https://cozy.tv/studio/replays/2025-03-01_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "studio" || len(info.Formats) != 1 || info.Duration != 7200 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseReplayJSON(`{}`, "studio", "x", "https://cozy.tv"); err == nil {
		t.Fatal("expected error for missing hls")
	}
}
