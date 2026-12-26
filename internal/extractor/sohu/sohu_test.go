package sohu

import (
	"net/url"
	"testing"
)

func TestSohuParseVRSJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tv.sohu.com/v/dXMvMTIzNDU2Lzc4OTAxMjMuc2h0bWw=.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tv.sohu.com/v/....html")
	}
	raw := []byte(`{"data":{"tvName":"Documentary Ep 1","totalDuration":2650.5,"hlsUrl":"https://hot.vrs.sohu.com/ipad7890123.m3u8","width":1920,"height":1080}}`)
	info, err := ParseVRSJSON(raw, "7890123", u.String())
	if err != nil {
		t.Fatalf("ParseVRSJSON: %v", err)
	}
	if info.Title != "Documentary Ep 1" || info.Duration != 2650 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
