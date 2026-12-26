package drtv

import (
	"net/url"
	"testing"
)

func TestDRTVParseItemJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.dr.dk/drtv/se/tv-avisen_456789")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL dr.dk/drtv/se/..._<id>")
	}
	raw := []byte(`{"id":"456789","title":"TV Avisen","duration":1740,"streams":[{"url":"https://drvod.akamaized.net/456789/master.m3u8","format":"hls"}]}`)
	info, err := ParseItemJSON(raw, "456789", u.String())
	if err != nil {
		t.Fatalf("ParseItemJSON: %v", err)
	}
	if info.Title != "TV Avisen" || info.Duration != 1740 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
