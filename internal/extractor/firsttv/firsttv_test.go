package firsttv

import (
	"net/url"
	"testing"
)

func TestFirstTVParsePlaylist(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.1tv.ru/shows/vremya/vypuski/vypusk-ot-01-01-2025")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL 1tv.ru")
	}
	raw := []byte(`[{"uid":123456,"title":"Новости","poster":"https://img.1tv.ru/p.jpg","duration":1800,"sources":[{"src":"//cdn.1tv.ru/master.m3u8","type":"application/x-mpegurl","res":"1080p"}]}]`)
	info, err := ParsePlaylist(raw, u.String())
	if err != nil {
		t.Fatalf("ParsePlaylist: %v", err)
	}
	if info.ID != "123456" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
