package twitcasting

import (
	"net/url"
	"testing"
)

func TestTwitCastingParseStreamServer(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://twitcasting.tv/jp_radio/movie/789456123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL twitcasting.tv/<user>/movie/<id>")
	}
	raw := []byte(`{"movie":{"id":789456123,"live":true},"tc-hls":{"streams":{"high":"https://dl.twitcasting.tv/jp_radio/download/789456123.m3u8"}}}`)
	info, err := ParseStreamServer(raw, "789456123", "jp_radio", u.String())
	if err != nil {
		t.Fatalf("ParseStreamServer: %v", err)
	}
	if !info.IsLive || info.Uploader != "jp_radio" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
