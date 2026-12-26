package la7

import (
	"net/url"
	"testing"
)

func TestLA7ParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.la7.it/otto-e-mezzo/video/dibattito-serale-541234")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL la7.it/.../video/...")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Otto e Mezzo"/></head><body><script>var m3u8 = "https://la7-vh.akamaihd.net/i/541234/master.m3u8";</script></body></html>`
	info, err := ParseWebpage(htmlDoc, "541234", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Otto e Mezzo" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
