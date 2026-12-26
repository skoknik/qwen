package saitosan

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://saitosan.net/b/123456")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://saitosan.net/terms")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseBroadcastJSON(t *testing.T) {
	raw := `{"title":"Evening Talk","status":"live","hls_url":"https://cdn.example.invalid/live/123456.m3u8","user":{"name":"HostJP"}}`
	info, err := ParseBroadcastJSON(raw, "123456", "https://saitosan.net/b/123456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Talk" || !info.IsLive || info.Uploader != "HostJP" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseBroadcastJSON(`{}`, "x", "https://saitosan.net"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
