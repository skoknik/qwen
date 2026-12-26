package bitmovin

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://streams.bitmovin.com/abcdef0123456789/embed")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseConfigJSON(t *testing.T) {
	sample := []byte(`{"title":"4K Demo","description":"HDR test","poster":"https://cdn.bitmovin.com/p.jpg","sources":{"hls":"https://cdn.bitmovin.com/master.m3u8","dash":"https://cdn.bitmovin.com/manifest.mpd"}}`)
	info, err := ParseConfigJSON(sample, "abcdef0123456789", "https://streams.bitmovin.com/abcdef0123456789/embed")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "4K Demo" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
