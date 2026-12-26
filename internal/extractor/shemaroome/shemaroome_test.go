package shemaroome

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.shemaroome.com/movies/classic-bollywood-hit")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.shemaroome.com/plans")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseItemJSON(t *testing.T) {
	raw := `{"title":"Classic Hit","duration":8100,"hls_url":"https://cdn.shemaroome.com/movie.m3u8"}`
	info, err := ParseItemJSON(raw, "classic-bollywood-hit", "https://www.shemaroome.com/movies/classic-bollywood-hit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Classic Hit" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseItemJSON(`{}`, "x", "https://www.shemaroome.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
