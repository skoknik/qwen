package onsen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.onsen.ag/program/radio-show")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.onsen.ag/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseProgramJSON(t *testing.T) {
	raw := `{"title":"Onsen Radio Show","contents":[{"id":"ep12","title":"Episode 12","duration":1820,"streaming_url":"https://cdn.onsen.ag/ep12.m3u8","movie":false}]}`
	info, err := ParseProgramJSON(raw, "radio-show", "https://www.onsen.ag/program/radio-show")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Onsen Radio Show" || len(info.Formats) != 1 || info.Duration != 1820 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseProgramJSON(`{}`, "x", "https://www.onsen.ag"); err == nil {
		t.Fatal("expected error for empty contents")
	}
}
