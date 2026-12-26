package spankbang

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://spankbang.com/8ab12/video/sample")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseStreamData(t *testing.T) {
	sample := []byte(`{"m3u8":["https://cdn.example.net/master.m3u8"],"1080p":["https://cdn.example.net/1080.mp4"],"720p":["https://cdn.example.net/720.mp4"]}`)
	info, err := ParseStreamData(sample, "8ab12", "https://spankbang.com/8ab12/video/sample")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 3 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
