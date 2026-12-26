package npo

import (
	"net/url"
	"testing"
)

func TestNPOParseMediaJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.npostart.nl/nos-journaal/15-03-2025/POW_05812345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL npostart.nl/.../POW_05812345")
	}
	raw := []byte(`{"title":"NOS Journaal","duration":1500,"seriesTitle":"NOS","streams":[{"url":"https://npo-hls.akamaized.net/POW_05812345.m3u8","type":"hls"}]}`)
	info, err := ParseMediaJSON(raw, "POW_05812345", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON: %v", err)
	}
	if info.Title != "NOS Journaal" || info.Duration != 1500 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
