package goext

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://abc.go.com/shows/shark-tank/video/vdka0_456789")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://abc.go.com/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"video":[{"id":"VDKA123","title":"Season Premiere","duration":2520000,"assets":{"asset":[{"format":"MOV","value":"https://cdn.go.com/vdka123.m3u8"}]}}]}`
	info, err := ParseVideoJSON(raw, "VDKA123", "https://abc.go.com/shows/shark-tank/video/vdka123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Season Premiere" || info.Duration != 2520 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://abc.go.com"); err == nil {
		t.Fatal("expected error for empty video list")
	}
}
