package nosnl

import (
	"net/url"
	"testing"
)

func TestNOSNLParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://nos.nl/video/2512345-weerbericht-nederland")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nos.nl/video/<id>-...")
	}
	htmlDoc := `<html><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"data":{"title":"Weerbericht Nederland","duration":185,"streamUrl":"https://cdn.nos.nl/2512345/master.m3u8"}}}}</script></html>`
	info, err := ParseWebpage(htmlDoc, "2512345", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Weerbericht Nederland" || info.Duration != 185 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
