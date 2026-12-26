package mave

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cloud.mave.digital/54321")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://mave.digital/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"title":"Dev Podcast Ep 42","duration":2100,"audio_url":"https://cdn.mave.digital/ep42.mp3"}`
	info, err := ParseEpisodeJSON(raw, "54321", "https://cloud.mave.digital/54321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Dev Podcast Ep 42" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://mave.digital"); err == nil {
		t.Fatal("expected error for missing audio_url")
	}
}
