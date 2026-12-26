package webcaster

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://bl.webcaster.pro/media/start/free/abc12345")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://webcaster.pro/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseFeedJSON(t *testing.T) {
	raw := `{"title":"Studio Feed","duration":640,"hls":"https://cdn.webcaster.pro/abc12345.m3u8"}`
	info, err := ParseFeedJSON(raw, "abc12345", "https://bl.webcaster.pro/media/start/free/abc12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Studio Feed" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseFeedJSON(`{}`, "x", "https://webcaster.pro"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
