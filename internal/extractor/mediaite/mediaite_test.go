package mediaite

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mediaite.com/tv/morning-interview-clip/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.mediaite.com/about/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"med91","title":"Morning Interview Clip","duration":210,"mp4":"https://cdn.mediaite.com/med91.mp4"}`
	info, err := ParseVideoJSON(raw, "morning-interview-clip", "https://www.mediaite.com/tv/morning-interview-clip/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "med91" || info.Title != "Morning Interview Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.mediaite.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
