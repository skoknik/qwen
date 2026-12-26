package cspan

import (
	"net/url"
	"testing"
)

func TestCSPANParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.c-span.org/video/?531234-1/senate-hearing")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL c-span.org/video/?531234-1/...")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Senate Committee Hearing"/></head><body><script>var src = "https://skystreams-lh.akamaihd.net/i/531234/master.m3u8";</script></body></html>`
	info, err := ParseWebpage(htmlDoc, "531234-1", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Senate Committee Hearing" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
