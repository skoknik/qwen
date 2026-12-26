package vice

import (
	"net/url"
	"testing"
)

func TestViceParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://video.vice.com/en_us/video/cyber-documentary/65a1b2c3d4")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL video.vice.com/.../video/...")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Cyber Doc"/></head><body><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"id":"65a1b2c3d4","title":"Cyber Documentary","dek":"Deep dive","duration":1420,"stream_url":"https://cdn.vice.com/65a1b2c3d4/master.m3u8"}}}}</script></body></html>`
	info, err := ParseWebpage(htmlDoc, "65a1b2c3d4", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Cyber Documentary" || info.Duration != 1420 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
