package rai

import (
	"net/url"
	"testing"
)

func TestRaiParseJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.raiplay.it/video/2025/01/tg1-abc123.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL raiplay.it/video/...html")
	}
	raw := []byte(`{"id":"ContentItem-abc123","name":"TG1","video":{"content_url":"https://mediapolisvod.rai.it/master.m3u8"}}`)
	info, err := ParseRaiPlayJSON(raw, u.String())
	if err != nil {
		t.Fatalf("ParseRaiPlayJSON: %v", err)
	}
	if info.Title != "TG1" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
