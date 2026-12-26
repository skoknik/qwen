package niconicochannelplus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://nicochannel.jp/sample-channel/video/sm9abc123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://nicochannel.jp/terms")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Channel Special Stream","duration":3600,"hlsUrl":"https://cdn.nicochannel.jp/sm9abc123.m3u8"}`
	info, err := ParseVideoJSON(raw, "sm9abc123", "https://nicochannel.jp/sample-channel/video/sm9abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Channel Special Stream" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://nicochannel.jp"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
