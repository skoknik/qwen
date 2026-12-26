package mzaalo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mzaalo.com/play/movie/MZ984512")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.mzaalo.com/browse")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"title":"Classic Cinema","duration":7200,"hls_url":"https://cdn.mzaalo.com/MZ984512.m3u8"}`
	info, err := ParseContentJSON(raw, "MZ984512", "https://www.mzaalo.com/play/movie/MZ984512")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Classic Cinema" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://www.mzaalo.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
