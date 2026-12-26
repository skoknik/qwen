package yandexmusic

import (
	"net/url"
	"strings"
	"testing"
)

func TestYandexMusicParseTrackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://music.yandex.ru/album/123456/track/78901234")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL music.yandex.ru/album/.../track/...")
	}
	raw := []byte(`{"track":{"id":"78901234","title":"Midnight City","durationMs":243000,"coverUri":"avatars.yandex.net/get-music/1/%%","artists":[{"name":"Synthwave"}],"albums":[{"title":"Night Drive"}],"downloadInfo":{"host":"s1.storage.yandex.net","path":"/rmusic/U2FsdGVk/track.mp3","ts":"65f00001","s":"abcdef","codec":"mp3","bitrateInKbps":320}}}`)
	info, err := ParseTrackJSON(raw, "78901234", u.String())
	if err != nil {
		t.Fatalf("ParseTrackJSON: %v", err)
	}
	if info.Title != "Midnight City" || info.Artist != "Synthwave" || info.Duration != 243 || len(info.Formats) != 1 || !strings.Contains(info.Formats[0].URL, "/get-mp3/") {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
