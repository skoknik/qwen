package bloomberg

import (
	"net/url"
	"testing"
)

func TestBloombergParseEmbed(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.bloomberg.com/news/videos/2025-01-01/markets-open")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL bloomberg.com/news/videos/...")
	}
	raw := []byte(`{"id":"bmmr123","title":"Markets Open","duration":120000,"streams":[{"url":"https://cdn.bloomberg.com/bmmr123.m3u8","muxing_format":"TS"}]}`)
	info, err := ParseEmbedJSON(raw, "bmmr123", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedJSON: %v", err)
	}
	if info.Duration != 120 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
