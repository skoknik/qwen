package nbc

import (
	"net/url"
	"testing"
)

func TestNBCParseMetadata(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nbc.com/saturday-night-live/video/opening-monologue/4012345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nbc.com/.../video/...")
	}
	raw := []byte(`{"data":{"video":{"id":"4012345","title":"Opening Monologue","duration":360,"hls":"https://cdn.nbc.com/4012345.m3u8"}}}`)
	info, err := ParseMetadata(raw, "4012345", u.String())
	if err != nil {
		t.Fatalf("ParseMetadata: %v", err)
	}
	if info.Title != "Opening Monologue" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
