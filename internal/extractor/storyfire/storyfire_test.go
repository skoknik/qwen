package storyfire

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://storyfire.com/video-details/5df1d132b6378700117f9181")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://storyfire.com/trending")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseDetailJSON(t *testing.T) {
	raw := `{"video":{"title":"Creator Vlog","username":"host1","videoDuration":312,"vimeoVideoURL":"https://cdn.example.invalid/vlog.m3u8"}}`
	info, err := ParseDetailJSON(raw, "5df1d132b6378700117f9181", "https://storyfire.com/video-details/5df1d132b6378700117f9181")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Creator Vlog" || info.Duration != 312 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseDetailJSON(`{}`, "x", "https://storyfire.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
