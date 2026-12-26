package eggs

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://eggs.mu/artist/sampleband/song/1a2b3c4d-5e6f")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://eggs.mu/ranking")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSongJSON(t *testing.T) {
	raw := `{"title":"Midnight Tokyo","artist":"Sample Band","duration":215,"hls_url":"https://cdn.eggs.mu/song.m3u8"}`
	info, err := ParseSongJSON(raw, "1a2b3c4d-5e6f", "https://eggs.mu/artist/sampleband/song/1a2b3c4d-5e6f")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Midnight Tokyo" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSongJSON(`{}`, "x", "https://eggs.mu"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
