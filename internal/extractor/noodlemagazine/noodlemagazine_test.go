package noodlemagazine

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://noodlemagazine.com/watch/-12345_67890")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://noodlemagazine.com/video/search")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePlaylistJSON(t *testing.T) {
	raw := `{"title":"Sample Noodle Clip","sources":[{"file":"https://cdn.example.invalid/720.mp4","label":"720p"},{"file":"https://cdn.example.invalid/480.mp4","label":"480p"}]}`
	info, err := ParsePlaylistJSON(raw, "-12345_67890", "https://noodlemagazine.com/watch/-12345_67890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Noodle Clip" || info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePlaylistJSON(`{}`, "x", "https://noodlemagazine.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
