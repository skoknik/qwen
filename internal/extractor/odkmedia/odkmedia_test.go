package odkmedia

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ondemandchina.com/en/watch/drama-ep-1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ondemandchina.com/en/home")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"title":"Drama Ep 1","duration":2700,"hls_url":"https://cdn.odkmedia.io/ep1.m3u8"}`
	info, err := ParseEpisodeJSON(raw, "drama-ep-1", "https://www.ondemandchina.com/en/watch/drama-ep-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Drama Ep 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://odkmedia.io"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
