package rcs

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.corriere.it/cronaca/video-slug/12345678-1234-1234-1234-123456789abc")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://video.corriere.it/cronaca/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Cronaca Oggi","duration":190,"hls":"https://cdn.corriere.it/v1.m3u8"}`
	info, err := ParseVideoJSON(raw, "12345678-1234-1234-1234-123456789abc", "https://video.corriere.it/cronaca/video-slug/12345678-1234-1234-1234-123456789abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Cronaca Oggi" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://video.corriere.it"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
