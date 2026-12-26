package hse

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hse.de/dpl/c/tv-shows/475210")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.hse.de/dpl/p/product/123")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseShowJSON(t *testing.T) {
	raw := `{"title":"Kitchen Live","duration":3600,"hls":"https://cdn.hse.de/475210.m3u8"}`
	info, err := ParseShowJSON(raw, "475210", "https://www.hse.de/dpl/c/tv-shows/475210")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Kitchen Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseShowJSON(`{}`, "x", "https://www.hse.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
