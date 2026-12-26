package toongoggles

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.toongoggles.com/shows/217143/talking-tom/episode/217144/pilot")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.toongoggles.com/games")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"title":"Pilot Episode","duration":660,"hls":"https://cdn.toongoggles.com/217144.m3u8"}`
	info, err := ParseEpisodeJSON(raw, "217144", "https://www.toongoggles.com/shows/217143/talking-tom/episode/217144/pilot")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Pilot Episode" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://www.toongoggles.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
