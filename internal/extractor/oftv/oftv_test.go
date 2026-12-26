package oftv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://of.tv/video/cooking-ep-5")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://of.tv/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Cooking Show Ep 5","duration":960,"hls_url":"https://cdn.of.tv/ep5.m3u8"}`
	info, err := ParseVideoJSON(raw, "cooking-ep-5", "https://of.tv/video/cooking-ep-5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Cooking Show Ep 5" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://of.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
