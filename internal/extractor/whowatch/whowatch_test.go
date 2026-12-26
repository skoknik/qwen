package whowatch

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://whowatch.tv/viewer/23456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlayJSON(t *testing.T) {
	sample := []byte(`{"live":{"id":23456789,"title":"Evening Stream","live_status":"PUBLISHING","user":{"name":"Sora"}},"hls_url":"https://hls.whowatch.tv/live.m3u8"}`)
	info, err := ParsePlayJSON(sample, "23456789", "https://whowatch.tv/viewer/23456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if !info.IsLive || info.Title != "Evening Stream" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
