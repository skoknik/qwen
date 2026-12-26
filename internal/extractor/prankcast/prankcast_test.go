package prankcast

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://prankcast.com/host/showreel/9001-late-night")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://prankcast.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSSRJSON(t *testing.T) {
	raw := `{"broadcast_title":"Late Night Radio","user_name":"host","recording_url":"https://cdn.example.invalid/9001.mp3","duration":610}`
	info, err := ParseSSRJSON(raw, "9001", "https://prankcast.com/host/showreel/9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Late Night Radio" || info.Duration != 610 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSSRJSON(`{}`, "x", "https://prankcast.com"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
