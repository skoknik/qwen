package tvp

import (
	"net/url"
	"testing"
)

func TestTVPParsePlaylistJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://vod.tvp.pl/filmy-dokumentalne,163/historia-polski,74185296")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL vod.tvp.pl/...,74185296")
	}
	raw := []byte(`{"title":"Historia Polski","duration":3120,"sources":{"HLS":[{"src":"https://cdn.tvp.pl/74185296/master.m3u8"}]}}`)
	info, err := ParsePlaylistJSON(raw, "74185296", u.String())
	if err != nil {
		t.Fatalf("ParsePlaylistJSON: %v", err)
	}
	if info.Title != "Historia Polski" || info.Duration != 3120 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
