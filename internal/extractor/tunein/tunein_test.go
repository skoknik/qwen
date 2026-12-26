package tunein

import (
	"net/url"
	"testing"
)

func TestTuneInAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tunein.com/radio/Jazz24-885-s34682/")
	if !e.Accept(u) {
		t.Fatal("expected tunein station URL to be accepted")
	}
	raw := []byte(`{"head":{"status":"200","title":"Jazz24"},"body":[{"element":"audio","url":"https://live.wostreaming.net/direct/ppm-jazz24aac-ibc1","media_type":"aac","bitrate":128},{"element":"audio","url":"https://live.wostreaming.net/manifest/jazz24.m3u8","media_type":"hls","bitrate":192}]}`)
	info, err := ParseTuneJSON(raw, "s34682", u.String())
	if err != nil {
		t.Fatalf("ParseTuneJSON error: %v", err)
	}
	if !info.IsLive || info.Title != "Jazz24" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.Formats[1].Protocol != "m3u8" {
		t.Fatalf("expected m3u8 protocol, got %s", info.Formats[1].Protocol)
	}
}
