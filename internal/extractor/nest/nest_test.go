package nest

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.nest.com/live/abcdef1234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://video.nest.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseCameraJSON(t *testing.T) {
	raw := `{"items":[{"name":"Front Porch","is_streaming":true,"live_stream_url":"https://stream.nest.com/live.m3u8"}]}`
	info, err := ParseCameraJSON(raw, "abcdef1234", "https://video.nest.com/live/abcdef1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Front Porch" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseCameraJSON(`{}`, "x", "https://video.nest.com"); err == nil {
		t.Fatal("expected error for missing items")
	}
}
