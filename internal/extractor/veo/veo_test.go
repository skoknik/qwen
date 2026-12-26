package veo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://app.veo.co/matches/20260101-club-a-vs-club-b/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://app.veo.co/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMatchJSON(t *testing.T) {
	raw := `{"title":"Club A vs Club B","duration":5400,"videos":[{"url":"https://cdn.example.invalid/match.mp4","width":1920,"height":1080}]}`
	info, err := ParseMatchJSON(raw, "20260101-match", "https://app.veo.co/matches/20260101-match/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Club A vs Club B" || info.Duration != 5400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMatchJSON(`{}`, "x", "https://app.veo.co"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
