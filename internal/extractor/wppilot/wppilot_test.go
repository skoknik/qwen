package wppilot

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://pilot.wp.pl/tv/tvp1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://pilot.wp.pl/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseChannelJSON(t *testing.T) {
	raw := `{"data":{"name":"TVP 1 HD","stream_channel":[{"type":"hls","url":"https://cdn.pilot.wp.pl/tvp1.m3u8"}]}}`
	info, err := ParseChannelJSON(raw, "tvp1", "https://pilot.wp.pl/tv/tvp1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "TVP 1 HD" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseChannelJSON(`{}`, "x", "https://pilot.wp.pl"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
