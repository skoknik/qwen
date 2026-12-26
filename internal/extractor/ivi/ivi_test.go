package ivi

import (
	"net/url"
	"testing"
)

func TestIviParseAPIResponse(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ivi.ru/watch/100072")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ivi.ru/watch/...")
	}
	raw := []byte(`{"result":{"id":100072,"title":"Фильм","duration":5400,"files":[{"url":"https://cdn.ivi.ru/100072_1080.mp4","content_format":"MP4-hi1080"}]}}`)
	info, err := ParseAPIResponse(raw, "100072", u.String())
	if err != nil {
		t.Fatalf("ParseAPIResponse: %v", err)
	}
	if info.Title != "Фильм" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
