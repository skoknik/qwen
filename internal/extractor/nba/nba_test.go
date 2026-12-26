package nba

import (
	"net/url"
	"testing"
)

func TestNBAParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nba.com/watch/video/top-10-plays-of-the-night")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nba.com/watch/video/...")
	}
	htmlDoc := `<html><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"video":{"id":"nba12345","title":"Top 10 Plays","duration":185,"hlsUrl":"https://cdn.nba.com/nba12345/master.m3u8"}}}}</script></html>`
	info, err := ParseWebpage(htmlDoc, "top-10-plays-of-the-night", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Top 10 Plays" || info.Duration != 185 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
