package cbc

import (
	"net/url"
	"testing"
)

func TestCBCParseValidationJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.cbc.ca/player/play/video/9.6543210")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cbc.ca/player/play/video/...")
	}
	raw := []byte(`{"url":"https://cbclivedash-i.akamaihd.net/hls/live/96543210/master.m3u8","title":"The National"}`)
	info, err := ParseValidationJSON(raw, "9.6543210", u.String())
	if err != nil {
		t.Fatalf("ParseValidationJSON: %v", err)
	}
	if info.Title != "The National" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
