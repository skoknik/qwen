package vrt

import (
	"net/url"
	"testing"
)

func TestVRTParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.vrt.be/vrtmax/a-z/het-journaal/2025/het-journaal-het-journaal-19u-20250315/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL vrt.be/vrtmax/a-z/...")
	}
	raw := []byte(`{"title":"Het Journaal 19u","duration":2400000,"targetUrls":[{"type":"HLS","url":"https://ondemand.vrtcdn.be/journaal/master.m3u8"}]}`)
	info, err := ParseVideoJSON(raw, "het-journaal-19u-20250315", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Het Journaal 19u" || info.Duration != 2400 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
