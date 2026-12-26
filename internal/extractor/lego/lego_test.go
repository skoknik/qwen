package lego

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.lego.com/en-us/kids/videos/ninjago/a1b2c3d4-e5f6")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.lego.com/en-us/themes")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Ninjago Trailer","duration":125,"hls_url":"https://cdn.lego.com/ninjago.m3u8"}`
	info, err := ParseVideoJSON(raw, "a1b2c3d4-e5f6", "https://www.lego.com/en-us/kids/videos/ninjago/a1b2c3d4-e5f6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Ninjago Trailer" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.lego.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
