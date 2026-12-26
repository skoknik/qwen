package ustream

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.ibm.com/recorded/132456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"video":{"id":"132456789","title":"ISS Live Replay","description":"Orbit view","length":1800,"thumbnail":{"default":"https://cdn.ustream.tv/t.jpg"},"media_urls":{"hls":"https://cdn.ustream.tv/master.m3u8"}}}`)
	info, err := ParseVideoJSON(sample, "132456789", "https://video.ibm.com/recorded/132456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "ISS Live Replay" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
