package parti

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://parti.com/creator/streamer99")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://parti.com/explore")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseChannelJSON(t *testing.T) {
	raw := `{"channel_info":{"event_name":"Night Stream","user_name":"streamer99","is_streaming_live_now":true,"playback_url":"https://live.parti.com/streamer99.m3u8"}}`
	info, err := ParseChannelJSON(raw, "streamer99", "https://parti.com/creator/streamer99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Night Stream" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseChannelJSON(`{}`, "x", "https://parti.com"); err == nil {
		t.Fatal("expected error for missing playback_url")
	}
}
