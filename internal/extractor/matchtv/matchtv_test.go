package matchtv

import (
	"net/url"
	"testing"
)

func TestMatchTVParseVideoData(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://matchtv.ru/football/matchtvvideo_NI123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL matchtv.ru/football/...")
	}
	raw := []byte(`{"id":123,"title":"Обзор матча","duration":320,"stream":{"hls":"https://cdn.matchtv.ru/123.m3u8"}}`)
	info, err := ParseVideoData(raw, "123", u.String())
	if err != nil {
		t.Fatalf("ParseVideoData: %v", err)
	}
	if info.Title != "Обзор матча" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
