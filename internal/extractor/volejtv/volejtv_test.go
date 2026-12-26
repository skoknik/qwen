package volejtv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://volej.tv/match/42501")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://volej.tv/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMatchJSON(t *testing.T) {
	raw := `{"title":"Extraliga Final","duration":5400,"hls_url":"https://cdn.volej.tv/42501.m3u8"}`
	info, err := ParseMatchJSON(raw, "42501", "https://volej.tv/match/42501")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Extraliga Final" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMatchJSON(`{}`, "x", "https://volej.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
