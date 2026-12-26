package hytale

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://hytale.com/news/2025/6/summer-dev-update")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://hytale.com/media")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePostJSON(t *testing.T) {
	raw := `{"title":"Summer Dev Update","body":"<video src=\"https://cdn.hytale.com/clip.mp4\"></video>"}`
	info, err := ParsePostJSON(raw, "summer-dev-update", "https://hytale.com/news/2025/6/summer-dev-update")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Summer Dev Update" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePostJSON(`{"title":"No Video","body":"text"}`, "x", "https://hytale.com"); err == nil {
		t.Fatal("expected error for missing videos")
	}
}
