package yandexvideo

import (
	"net/url"
	"testing"
)

func TestYandexVideoParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://dzen.ru/video/watch/65a1b2c3d4e5f60708090a0b")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL dzen.ru/video/watch/...")
	}
	html := []byte(`<meta property="og:title" content="Ролик на Дзене"><script>{"hls":"https://strm.yandex.ru/vh-zen/master.m3u8"}</script>`)
	info, err := ParsePage(html, "65a1b2c3d4e5f60708090a0b", u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.Title != "Ролик на Дзене" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
