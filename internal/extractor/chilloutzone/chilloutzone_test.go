package chilloutzone

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.chilloutzone.net/video/amazing-domino-chain.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.chilloutzone.net/bilder/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Amazing Domino Chain","duration":62,"mediaUrl":"https://cdn.chilloutzone.net/domino.mp4"}`
	info, err := ParseVideoJSON(raw, "amazing-domino-chain", "https://www.chilloutzone.net/video/amazing-domino-chain.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Amazing Domino Chain" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.chilloutzone.net"); err == nil {
		t.Fatal("expected error for missing mediaUrl")
	}
}
