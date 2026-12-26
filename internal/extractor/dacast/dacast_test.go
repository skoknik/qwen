package dacast

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://iframe.dacast.com/vod/12345678-1234/abcdef12-5678")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseAccessJSON(t *testing.T) {
	sample := []byte(`{"hls":"https://cdn.dacast.com/master.m3u8","title":"Live Broadcast","description":"Event stream"}`)
	info, err := ParseAccessJSON(sample, "12345678-1234/abcdef12-5678", "https://iframe.dacast.com/vod/12345678-1234/abcdef12-5678")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Live Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
