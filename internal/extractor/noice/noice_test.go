package noice

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://open.noice.id/content/a1b2c3d4-e5f6-7890")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://open.noice.id/discover")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"title":"Jakarta Podcast","duration":1840,"audio_url":"https://cdn.noice.id/ep1.mp3"}`
	info, err := ParseContentJSON(raw, "a1b2c3d4", "https://open.noice.id/content/a1b2c3d4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Jakarta Podcast" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://open.noice.id"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
