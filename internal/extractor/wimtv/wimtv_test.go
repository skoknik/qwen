package wimtv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.wim.tv/video/a1b2c3d4-e5f6")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.wim.tv/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Italian Stage","duration":2100,"hls_url":"https://cdn.wim.tv/stream.m3u8"}`
	info, err := ParseVideoJSON(raw, "a1b2c3d4-e5f6", "https://www.wim.tv/video/a1b2c3d4-e5f6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Italian Stage" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.wim.tv"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
