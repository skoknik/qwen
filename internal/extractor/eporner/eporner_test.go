package eporner

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.eporner.com/video-AbCdEf12345/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseSourcesJSON(t *testing.T) {
	sample := []byte(`{"sources":{"hls":{"auto":{"src":"https://cdn.example.net/master.m3u8"}},"mp4":{"1080p":{"src":"https://cdn.example.net/1080.mp4"}}}}`)
	info, err := ParseSourcesJSON(sample, "AbCdEf12345", "https://www.eporner.com/video-AbCdEf12345/sample-clip/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
