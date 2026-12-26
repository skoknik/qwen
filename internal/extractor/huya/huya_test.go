package huya

import (
	"net/url"
	"testing"
)

func TestHuyaParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.huya.com/660000")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL huya.com/660000")
	}
	htmlDoc := `<html><script>var hyPlayerConfig = {"title":"Esports Finals","nick":"ProCast","streams":[{"url":"https://al.hls.huya.com/src/660000.m3u8","bitrate":4000,"cdn":"AL"}]};</script></html>`
	info, err := ParseWebpage(htmlDoc, "660000", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Esports Finals" || info.Uploader != "ProCast" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
