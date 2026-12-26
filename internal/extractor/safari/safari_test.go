package safari

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://learning.oreilly.com/videos/go-programming/9781098123456/9781098123456-video1/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://learning.oreilly.com/home/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseClipJSON(t *testing.T) {
	raw := `{"title":"Concurrency Patterns in Go","duration_seconds":420,"hls_url":"https://cdn.example.invalid/go/master.m3u8"}`
	info, err := ParseClipJSON(raw, "video1", "https://learning.oreilly.com/videos/go-programming/9781098123456/video1/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Concurrency Patterns in Go" || info.Duration != 420 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseClipJSON(`{}`, "x", "https://learning.oreilly.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
