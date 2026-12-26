package twentymin

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.20min.ch/video/schweiz-news-update-103051298")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.20min.ch/wetter")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"News Update","duration":142,"hls":"https://cdn.20min.ch/103051298.m3u8","mp4High":"https://cdn.20min.ch/103051298_h.mp4"}`
	info, err := ParseVideoJSON(raw, "103051298", "https://www.20min.ch/video/schweiz-news-update-103051298")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "News Update" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.20min.ch"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
