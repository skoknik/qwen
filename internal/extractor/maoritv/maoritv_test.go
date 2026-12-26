package maoritv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.maoriplus.co.nz/shows/te-ao-marama")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.maoriplus.co.nz/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Te Ao Mārama","duration":1800,"hls":"https://cdn.maoriplus.co.nz/ep1.m3u8","dash":"https://cdn.maoriplus.co.nz/ep1.mpd"}`
	info, err := ParseVideoJSON(raw, "te-ao-marama", "https://www.maoriplus.co.nz/shows/te-ao-marama")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Te Ao Mārama" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.maoriplus.co.nz"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
