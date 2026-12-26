package orf

import (
	"net/url"
	"testing"
)

func TestORFParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://on.orf.at/video/14223344/zib-1")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL on.orf.at/video/14223344/...")
	}
	raw := []byte(`{"title":"ZIB 1","exact_duration":1320000,"sources":{"hls":[{"src":"https://apasfiis.sf.apa.at/14223344/playlist.m3u8","quality":"Q8C"}]}}`)
	info, err := ParseEpisodeJSON(raw, "14223344", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "ZIB 1" || info.Duration != 1320 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
