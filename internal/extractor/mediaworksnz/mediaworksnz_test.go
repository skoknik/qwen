package mediaworksnz

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.threenow.co.nz/shows/newshub-live/S1234-567")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.threenow.co.nz/live-tv")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Newshub Live at 6pm","synopsis":"Daily bulletin","duration":3300,"streamUrl":"https://cdn.threenow.co.nz/live.m3u8"}`
	info, err := ParseVideoJSON(raw, "S1234-567", "https://www.threenow.co.nz/shows/newshub-live/S1234-567")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Newshub Live at 6pm" || len(info.Formats) != 1 || info.Duration != 3300 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.threenow.co.nz"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
