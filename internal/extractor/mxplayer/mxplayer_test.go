package mxplayer

import (
	"net/url"
	"testing"
)

func TestMXPlayerAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mxplayer.in/movie/watch-sample-0123456789abcdef0123456789abcdef")
	if !e.Accept(u) {
		t.Fatal("expected mxplayer URL to be accepted")
	}
	raw := []byte(`{"id":"0123456789abcdef0123456789abcdef","title":"Sample Movie","duration":5400,"stream":{"hls":{"high":"https://llvod.mxplay.com/video/high.m3u8"}}}`)
	info, err := ParseVideoJSON(raw, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Sample Movie" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
