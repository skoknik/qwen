package thechosen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://watch.thechosen.tv/video/184683594334")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://watch.thechosen.tv/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Season 1 Episode 1","duration":3240,"hls":"https://cdn.thechosen.tv/184683594334.m3u8"}`
	info, err := ParseVideoJSON(raw, "184683594334", "https://watch.thechosen.tv/video/184683594334")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Season 1 Episode 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://watch.thechosen.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
