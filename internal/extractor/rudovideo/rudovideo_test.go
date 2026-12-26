package rudovideo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://rudo.video/vod/bK9x2m")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://rudo.video/docs")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<title>Channel Live</title><script>file: "https://cdn.example.invalid/live/bK9x2m/playlist.m3u8"</script>`
	info, err := ParsePage(page, "bK9x2m", "https://rudo.video/live/bK9x2m", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Channel Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://rudo.video", false); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
