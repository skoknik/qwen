package medialaan

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hln.be/video/nieuws-clip~a1b2c3d4")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.hln.be/sport")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Nieuws Clip","duration":125,"hls":"https://cdn.medialaan.io/a1b2c3d4.m3u8"}`
	info, err := ParseVideoJSON(raw, "a1b2c3d4", "https://www.hln.be/video/nieuws-clip~a1b2c3d4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nieuws Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.hln.be"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
