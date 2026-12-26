package newspicks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://newspicks.com/movie-series/11?movieId=2845")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://newspicks.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"HORIE ONE","duration":2400,"hlsUrl":"https://cdn.newspicks.com/2845.m3u8"}`
	info, err := ParseVideoJSON(raw, "2845", "https://newspicks.com/movie-series/11?movieId=2845")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "HORIE ONE" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://newspicks.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
