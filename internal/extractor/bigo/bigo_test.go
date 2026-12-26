package bigo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bigo.tv/en/123456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseStudioJSON(t *testing.T) {
	sample := []byte(`{"data":{"room_topic":"Live Music","nick_name":"Mina","alive":1,"hls_src":"https://hls.bigo.tv/live.m3u8","snapshot":"https://img.bigo.tv/s.jpg"}}`)
	info, err := ParseStudioJSON(sample, "123456789", "https://www.bigo.tv/en/123456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if !info.IsLive || info.Title != "Live Music" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
