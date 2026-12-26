package rte

import (
	"net/url"
	"testing"
)

func TestRTEAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rte.ie/player/series/prime-time/SI0000001234")
	if !e.Accept(u) {
		t.Fatal("expected RTÉ URL to be accepted")
	}
	raw := []byte(`{"shows":[{"id":"SI0000001234","title":"Prime Time","duration":2700000,"media:group":[{"hls_server":"https://cdn.rasset.ie","hls_url":"/hls-vod/1234/manifest.m3u8"}]}]}`)
	info, err := ParsePlaylistJSON(raw, "SI0000001234", u.String())
	if err != nil {
		t.Fatalf("ParsePlaylistJSON error: %v", err)
	}
	if info.Title != "Prime Time" || info.Duration != 2700 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
