package ceskatelevize

import (
	"net/url"
	"testing"
)

func TestCeskaTelevizeParseStreamData(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ceskatelevize.cz/porady/1097181328-udalosti/225411000100315/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ceskatelevize.cz/porady/...")
	}
	raw := []byte(`{"title":"Události","duration":2880,"streams":[{"url":"https://ct-vod.ceskatelevize.cz/225411000100315/master.m3u8","type":"hls"}]}`)
	info, err := ParseStreamData(raw, "225411000100315", u.String())
	if err != nil {
		t.Fatalf("ParseStreamData: %v", err)
	}
	if info.Title != "Události" || info.Duration != 2880 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
