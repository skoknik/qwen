package karaoketv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.karaoketv.co.il/song/58312")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.karaoketv.co.il/catalog")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSongJSON(t *testing.T) {
	raw := `{"title":"Classic Ballad","artist":"Singer","duration":215,"hls":"https://cdn.karaoketv.co.il/58312.m3u8"}`
	info, err := ParseSongJSON(raw, "58312", "https://www.karaoketv.co.il/song/58312")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Singer" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSongJSON(`{}`, "x", "https://www.karaoketv.co.il"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
