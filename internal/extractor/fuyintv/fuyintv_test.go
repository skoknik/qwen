package fuyintv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.fuyin.tv/content/view/movid/2458")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.fuyin.tv/category/all")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Episode 1","duration":2400,"stream_url":"https://cdn.fuyin.tv/2458.m3u8","mp4_url":"https://cdn.fuyin.tv/2458.mp4"}`
	info, err := ParseVideoJSON(raw, "2458", "https://www.fuyin.tv/content/view/movid/2458")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Episode 1" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.fuyin.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
