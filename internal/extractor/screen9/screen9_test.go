package screen9

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.screen9.tv/media/s9_98765")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://screen9.com/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Nordic Webcast","duration":1250,"hls_url":"https://cdn.screen9.com/s9_98765.m3u8"}`
	info, err := ParseMediaJSON(raw, "s9_98765", "https://play.screen9.tv/media/s9_98765")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nordic Webcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://screen9.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
