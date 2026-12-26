package zetland

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.zetland.dk/historie/s8d0a123-a8c12345-xyz")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.zetland.dk/om")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStoryJSON(t *testing.T) {
	raw := `{"title":"Klima Rapport","author":"Zetland","duration":980,"audio_url":"https://cdn.zetland.dk/story.mp3"}`
	info, err := ParseStoryJSON(raw, "s8d0a123", "https://www.zetland.dk/historie/s8d0a123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Klima Rapport" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStoryJSON(`{}`, "x", "https://www.zetland.dk"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
