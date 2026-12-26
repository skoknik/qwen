package inc

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.inc.com/video/founder-interview-2026.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.inc.com/magazine")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Founder Interview","duration":310,"hls_url":"https://cdn.inc.com/founder.m3u8"}`
	info, err := ParseVideoJSON(raw, "founder-interview-2026", "https://www.inc.com/video/founder-interview-2026.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Founder Interview" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.inc.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
