package vtm

import (
	"net/url"
	"testing"
)

func TestVTMParsePlayJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.vtmgo.be/vtmgo/afspelen/e12345-6789-abcd")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL vtmgo.be/vtmgo/afspelen/...")
	}
	raw := []byte(`{"video":{"title":"VTM Nieuws","durationSeconds":1920,"streams":[{"type":"hls","url":"https://vod.vtmgo.be/e12345/master.m3u8"}]}}`)
	info, err := ParsePlayJSON(raw, "e12345-6789-abcd", u.String())
	if err != nil {
		t.Fatalf("ParsePlayJSON: %v", err)
	}
	if info.Title != "VTM Nieuws" || info.Duration != 1920 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
