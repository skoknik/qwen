package cliprs

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.clip.rs/belgrade-news/54321")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.clip.rs/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Belgrade News","duration":120,"mp4_url":"https://cdn.clip.rs/54321.mp4"}`
	info, err := ParseVideoJSON(raw, "54321", "https://www.clip.rs/belgrade-news/54321")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Belgrade News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.clip.rs"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
