package caltrans

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cwwp2.dot.ca.gov/vm/loc/d4/tv101golden_gate.htm")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://cwwp2.dot.ca.gov/data/d4/cctv/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseCameraHTML(t *testing.T) {
	html := `<title>US-101 Golden Gate</title><script>var streamUrl = "https://wzmedia.dot.ca.gov/D4/tv101.stream/playlist.m3u8";</script>`
	info, err := ParseCameraHTML(html, "tv101golden_gate", "https://cwwp2.dot.ca.gov/vm/loc/d4/tv101golden_gate.htm")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsLive || info.Title != "US-101 Golden Gate" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseCameraHTML(`<html></html>`, "x", "https://cwwp2.dot.ca.gov"); err == nil {
		t.Fatal("expected error for missing m3u8")
	}
}
