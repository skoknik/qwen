package bbc

import (
	"net/url"
	"testing"
)

func TestBBCParseMediaSelector(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.bbc.co.uk/programmes/b006q2x0")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL bbc.co.uk/programmes/...")
	}
	raw := []byte(`{"media":[{"kind":"video","width":1280,"height":720,"connection":[{"href":"https://vod.bbc.co.uk/master.m3u8","transferFormat":"hls","supplier":"akamai"}]}]}`)
	info, err := ParseMediaSelector(raw, "b006q2x0", u.String())
	if err != nil {
		t.Fatalf("ParseMediaSelector: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
