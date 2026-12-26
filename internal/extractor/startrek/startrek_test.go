package startrek

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.startrek.com/videos/watch-strange-new-worlds-trailer")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.startrek.com/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"st42","title":"Strange New Worlds Trailer","duration":148,"hls":"https://cdn.startrek.com/st42.m3u8"}`
	info, err := ParseVideoJSON(raw, "watch-strange-new-worlds-trailer", "https://www.startrek.com/videos/watch-strange-new-worlds-trailer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "st42" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.startrek.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
