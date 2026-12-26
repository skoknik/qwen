package myvideoge

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.myvideo.ge/v/3910456")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.myvideo.ge/tv")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Tbilisi Highlights","author":"GeoMedia","duration":260,"mp4":"https://cdn.myvideo.ge/3910456.mp4"}`
	info, err := ParseVideoJSON(raw, "3910456", "https://www.myvideo.ge/v/3910456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "GeoMedia" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.myvideo.ge"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
