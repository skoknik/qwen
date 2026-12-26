package livejournal

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://user.livejournal.com/123456.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.livejournal.com/ratings/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Travel Vlog","author":"blogger","duration":310,"mp4":"https://cdn.livejournal.com/123456.mp4"}`
	info, err := ParseVideoJSON(raw, "123456", "https://user.livejournal.com/123456.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "blogger" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.livejournal.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
