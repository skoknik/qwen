package rcti

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rctiplus.com/programs/123/sinetron/episode/98765")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.rctiplus.com/tv")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Episode 10","duration":2600,"hlsUrl":"https://cdn.rctiplus.com/98765.m3u8"}`
	info, err := ParseVideoJSON(raw, "98765", "https://www.rctiplus.com/programs/123/sinetron/episode/98765")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Episode 10" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.rctiplus.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
