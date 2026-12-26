package streaks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://playback.api.streaks.jp/v1/projects/tv-asahi/medias/m_001")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://streaks.jp/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"name":"Japan Broadcast","duration":1800,"sources":[{"src":"https://cdn.streaks.jp/m_001.m3u8","type":"application/x-mpegURL"}]}`
	info, err := ParseMediaJSON(raw, "m_001", "https://playback.api.streaks.jp/v1/projects/tv-asahi/medias/m_001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Japan Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://streaks.jp"); err == nil {
		t.Fatal("expected error for missing sources")
	}
}
