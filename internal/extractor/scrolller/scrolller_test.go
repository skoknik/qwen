package scrolller

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://scrolller.com/nature-timelapse-abc123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://scrolller.com/login")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseItemJSON(t *testing.T) {
	raw := `{"title":"Nature Timelapse","subredditTitle":"EarthPorn","mediaSources":[{"url":"https://cdn.example.invalid/timelapse.mp4","width":1920,"height":1080}]}`
	info, err := ParseItemJSON(raw, "abc123", "https://scrolller.com/nature-timelapse-abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nature Timelapse" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseItemJSON(`{}`, "x", "https://scrolller.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
