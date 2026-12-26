package mixlr

import (
	"net/url"
	"testing"
)

func TestMixlrAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://mixlr.com/nts-radio")
	if !e.Accept(u) {
		t.Fatal("expected mixlr channel URL to be accepted")
	}
	raw := []byte(`{"data":{"id":"4091","attributes":{"title":"NTS Live","is_live":true,"hls_url":"https://edge.mixlr.com/channel/4091/playlist.m3u8"}}}`)
	info, err := ParseChannelJSON(raw, "nts-radio", u.String())
	if err != nil {
		t.Fatalf("ParseChannelJSON error: %v", err)
	}
	if !info.IsLive || info.Title != "NTS Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
