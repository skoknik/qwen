package cbs

import (
	"net/url"
	"testing"
)

func TestCBSParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.cbs.com/shows/survivor/video/abc123XYZ/episode-1/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cbs.com/shows/.../video/...")
	}
	raw := []byte(`{"contentId":"abc123XYZ","title":"Episode 1","duration":2500,"streaming":{"hls":"https://cdn.cbs.com/ep1.m3u8"}}`)
	info, err := ParseVideoJSON(raw, "abc123XYZ", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Episode 1" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
