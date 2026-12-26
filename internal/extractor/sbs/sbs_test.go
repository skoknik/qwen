package sbs

import (
	"net/url"
	"testing"
)

func TestSBSParsePDKVars(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.sbs.com.au/ondemand/watch/2345678901")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL sbs.com.au/ondemand/watch/<id>")
	}
	raw := []byte(`{"title":"World News","duration":3600,"releaseUrls":{"hls":"https://sbsvod.akamaized.net/2345678901/master.m3u8"}}`)
	info, err := ParsePDKVars(raw, "2345678901", u.String())
	if err != nil {
		t.Fatalf("ParsePDKVars: %v", err)
	}
	if info.Title != "World News" || info.Duration != 3600 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
