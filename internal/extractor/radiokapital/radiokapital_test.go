package radiokapital

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://radiokapital.pl/shows/ambient-nights/episode-42")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://radiokapital.pl/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"id":"rk42","title":"Ambient Nights #42","host":"DJ K","duration":3600,"audio_url":"https://cdn.radiokapital.pl/rk42.mp3"}`
	info, err := ParseEpisodeJSON(raw, "episode-42", "https://radiokapital.pl/shows/ambient-nights/episode-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "DJ K" || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://radiokapital.pl"); err == nil {
		t.Fatal("expected error for missing audio_url")
	}
}
