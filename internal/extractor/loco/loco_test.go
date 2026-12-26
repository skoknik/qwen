package loco

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://loco.gg/streamers/proplayer")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://loco.gg/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"BGMI Ranked","streamer_name":"ProPlayer","is_live":true,"stream_url":"https://cdn.loco.gg/live/proplayer.m3u8"}`
	info, err := ParseStreamJSON(raw, "proplayer", "https://loco.gg/streamers/proplayer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "BGMI Ranked" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://loco.gg"); err == nil {
		t.Fatal("expected error for missing stream_url")
	}
}
