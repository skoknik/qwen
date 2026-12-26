package viu

import (
	"net/url"
	"testing"
)

func TestViuParseStreamJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.viu.com/ott/hk/en/vod/2345678/Drama-Ep-1")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL viu.com/.../vod/<id>/...")
	}
	raw := []byte(`{"data":{"title":"Drama Ep 1","duration":3600,"stream":{"url":{"s1080p":"https://cdn.viu.com/2345678/1080p.m3u8"}}}}`)
	info, err := ParseStreamJSON(raw, "2345678", u.String())
	if err != nil {
		t.Fatalf("ParseStreamJSON: %v", err)
	}
	if info.Title != "Drama Ep 1" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
