package udn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.udn.com/embed/news/300040")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://video.udn.com/index")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseNewsJSON(t *testing.T) {
	raw := `{"title":"Taipei Report","duration":145,"video":{"m3u8":"https://cdn.udn.com/300040.m3u8"}}`
	info, err := ParseNewsJSON(raw, "300040", "https://video.udn.com/embed/news/300040")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Taipei Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseNewsJSON(`{}`, "x", "https://video.udn.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
