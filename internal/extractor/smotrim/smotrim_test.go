package smotrim

import (
	"net/url"
	"testing"
)

func TestSmotrimParseDataVideo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://smotrim.ru/video/2801234")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL smotrim.ru/video/...")
	}
	raw := []byte(`{"data":{"playlist":{"medialist":[{"id":2801234,"title":"Вести","duration":900,"sources":{"m3u8":{"auto":"https://cdn.smotrim.ru/2801234.m3u8"}}}]}}}`)
	info, err := ParseDataVideo(raw, "2801234", u.String())
	if err != nil {
		t.Fatalf("ParseDataVideo: %v", err)
	}
	if info.Title != "Вести" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
