package nhl

import (
	"net/url"
	"testing"
)

func TestNHLParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nhl.com/video/overtime-winner-6345678901")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nhl.com/video/...-<id>")
	}
	raw := []byte(`{"title":"Overtime Winner","fields":{"duration":145,"hlsUrl":"https://nhl-vod.akamaized.net/6345678901/master.m3u8"}}`)
	info, err := ParseVideoJSON(raw, "6345678901", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Overtime Winner" || info.Duration != 145 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
