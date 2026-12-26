package icareus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://suite.icareus.com/web/tv/player/embed/vod?assetId=984512")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://icareus.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseAssetJSON(t *testing.T) {
	raw := `{"name":"Helsinki Seminar","duration":2400,"hls_url":"https://cdn.icareus.com/984512.m3u8"}`
	info, err := ParseAssetJSON(raw, "984512", "https://suite.icareus.com/web/tv/player/embed/vod?assetId=984512")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Helsinki Seminar" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseAssetJSON(`{}`, "x", "https://suite.icareus.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
