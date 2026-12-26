package nebula

import (
	"net/url"
	"testing"
)

func TestNebulaParseVideoAPI(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://nebula.tv/videos/sample-video-slug")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nebula.tv/videos/...")
	}
	raw := []byte(`{"id":"neb1","slug":"sample-video-slug","title":"Deep Dive","duration":1200,"channel_title":"Creator","manifest":"https://cdn.nebula.app/stream.m3u8"}`)
	info, err := ParseVideoAPI(raw, "sample-video-slug", u.String())
	if err != nil {
		t.Fatalf("ParseVideoAPI: %v", err)
	}
	if info.Uploader != "Creator" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
