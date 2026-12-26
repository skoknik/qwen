package popcorntimes

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://popcorntimes.tv/de/m/A1X2B3/classic-cinema")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://popcorntimes.tv/de/genres")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMovieJSON(t *testing.T) {
	raw := `{"title":"Classic Cinema","duration":5400,"mp4":"https://cdn.popcorntimes.tv/A1X2B3.mp4"}`
	info, err := ParseMovieJSON(raw, "A1X2B3", "https://popcorntimes.tv/de/m/A1X2B3/classic-cinema")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Classic Cinema" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMovieJSON(`{}`, "x", "https://popcorntimes.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
