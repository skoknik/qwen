package faulio

import (
	"net/url"
	"testing"
)

func TestFaulioAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://player.faulio.com/video/al-arabiya-5512")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"News Bulletin","description":"Evening update","duration":900,"image":"https://cdn.faulio.com/p.jpg","blocks":{"hls":"https://cdn.faulio.com/5512.m3u8"}}`
	info, err := ParseVideoJSON(raw, "al-arabiya-5512", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "News Bulletin" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
