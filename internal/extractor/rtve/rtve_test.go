package rtve

import (
	"net/url"
	"testing"
)

func TestRTVEParseConfig(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.rtve.es/play/videos/telediario/td1/7012345/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL rtve.es/play/videos/...")
	}
	raw := []byte(`{"page":{"items":[{"id":"7012345","longTitle":"Telediario 1","duration":1800000,"qualities":[{"preset":"HD","url":"https://cdn.rtve.es/7012345.m3u8"}]}]}}`)
	info, err := ParseConfigJSON(raw, "7012345", u.String())
	if err != nil {
		t.Fatalf("ParseConfigJSON: %v", err)
	}
	if info.Duration != 1800 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
