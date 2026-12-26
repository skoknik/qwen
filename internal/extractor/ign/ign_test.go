package ign

import (
	"net/url"
	"testing"
)

func TestIGNParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ign.com/videos/elden-ring-boss-guide")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ign.com/videos/...")
	}
	htmlDoc := `<html><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"id":"ign98765","title":"Elden Ring Boss Guide","duration":540,"m3u8Url":"https://assets14.ign.com/videos/zencoder/master.m3u8","assets":[{"url":"https://assets14.ign.com/videos/1080.mp4","width":1920,"height":1080,"fps":60}]}}}}</script></html>`
	info, err := ParseWebpage(htmlDoc, "elden-ring-boss-guide", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Elden Ring Boss Guide" || info.Duration != 540 || len(info.Formats) != 2 || info.Formats[1].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
