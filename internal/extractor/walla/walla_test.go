package walla

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vod.walla.co.il/movie/2705958/the-movie")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vod.walla.co.il/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Walla Feature","duration":5100,"hls":"https://cdn.walla.co.il/2705958.m3u8"}`
	info, err := ParseVideoJSON(raw, "2705958", "https://vod.walla.co.il/movie/2705958/the-movie")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Walla Feature" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://vod.walla.co.il"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
