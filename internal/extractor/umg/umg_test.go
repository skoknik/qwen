package umg

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.universal-music.de/artist/videos/official-clip-478052")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.universal-music.de/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"headline":"Official Music Video","artist":"Demo Band","duration":215,"hlsUrl":"https://cdn.example.invalid/478052.m3u8"}`
	info, err := ParseVideoJSON(raw, "478052", "https://www.universal-music.de/artist/videos/official-clip-478052")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Official Music Video" || info.Uploader != "Demo Band" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.universal-music.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
