package roya

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://roya.tv/videos/194502")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://roya.tv/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Roya Evening News","duration":1500,"hls":"https://cdn.roya.tv/194502.m3u8"}`
	info, err := ParseVideoJSON(raw, "194502", "https://roya.tv/videos/194502")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Roya Evening News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://roya.tv"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
