package mocha

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.mocha.com.vn/vietnam-music-v123456.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://video.mocha.com.vn/trending")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"V-Pop MV","duration":245,"hls_url":"https://cdn.mocha.com.vn/123456.m3u8"}`
	info, err := ParseVideoJSON(raw, "123456", "https://video.mocha.com.vn/vietnam-music-v123456.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "V-Pop MV" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://video.mocha.com.vn"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
