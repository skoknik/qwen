package muenchentv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.muenchen.tv/mediathek/video/muenchen-heute-kompakt")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.muenchen.tv/kontakt")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"münchen heute","duration":900,"streamUrl":"https://stream.muenchen.tv/live.m3u8"}`
	info, err := ParseVideoJSON(raw, "muenchen-heute-kompakt", "https://www.muenchen.tv/mediathek/video/muenchen-heute-kompakt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "münchen heute" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.muenchen.tv"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
