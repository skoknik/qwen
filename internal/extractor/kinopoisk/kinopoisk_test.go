package kinopoisk

import (
	"net/url"
	"testing"
)

func TestKinopoiskParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.kinopoisk.ru/film/435/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL kinopoisk.ru/film/...")
	}
	html := []byte(`<script id="__NEXT_DATA__">{"props":{"title":"Зелёная миля","streamUrl":"https://strm.yandex.ru/trailer.m3u8"}}</script>`)
	info, err := ParsePage(html, "435", u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.Title != "Зелёная миля" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
