package thehighwire

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://thehighwire.com/ark-videos/episode-305")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://thehighwire.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"hw305","title":"Episode 305","duration":5400,"hls":"https://cdn.thehighwire.com/hw305.m3u8"}`
	info, err := ParseVideoJSON(raw, "episode-305", "https://thehighwire.com/ark-videos/episode-305")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "hw305" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://thehighwire.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
