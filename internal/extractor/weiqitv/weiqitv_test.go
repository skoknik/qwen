package weiqitv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.weiqitv.com/index/live_back/videoId/53c61e3e94814e04")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.weiqitv.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Go Championship Review","duration":3600,"hls_url":"https://cdn.weiqitv.com/53c61e3e.m3u8"}`
	info, err := ParseVideoJSON(raw, "53c61e3e94814e04", "https://www.weiqitv.com/index/live_back/videoId/53c61e3e94814e04")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Go Championship Review" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.weiqitv.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
