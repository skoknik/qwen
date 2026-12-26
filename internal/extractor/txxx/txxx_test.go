package txxx

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://txxx.com/videos/16575053/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://txxx.com/categories/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoFilesJSON(t *testing.T) {
	raw := `[{"video_url":"https://cdn.example.invalid/720.mp4","format":"_720p.mp4"}]`
	info, err := ParseVideoFilesJSON(raw, "16575053", "https://txxx.com/videos/16575053/sample-clip/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoFilesJSON(`[]`, "x", "https://txxx.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
