package myspace

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://myspace.com/band/video/live-session/109490011")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://myspace.com/discover/featured")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Live Session","artist":"Indie Band","duration":242,"hls":"https://cdn.myspace.com/109490011.m3u8"}`
	info, err := ParseMediaJSON(raw, "109490011", "https://myspace.com/band/video/live-session/109490011")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Indie Band" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://myspace.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
