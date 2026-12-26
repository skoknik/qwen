package varzesh3

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.varzesh3.com/video/341298/match-highlights")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://video.varzesh3.com/live")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Match Highlights","duration":315,"videoUrl":"https://cdn.varzesh3.com/341298.mp4"}`
	info, err := ParseVideoJSON(raw, "341298", "https://video.varzesh3.com/video/341298")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Match Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://video.varzesh3.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
