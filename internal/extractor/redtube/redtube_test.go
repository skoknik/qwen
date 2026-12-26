package redtube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.redtube.com/41234567")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaDefinitions(t *testing.T) {
	sample := []byte(`[{"format":"hls","quality":"1080","videoUrl":"https://cdn.example.net/master.m3u8"},{"format":"mp4","quality":"720","videoUrl":"https://cdn.example.net/720.mp4"}]`)
	info, err := ParseMediaDefinitions(sample, "41234567", "https://www.redtube.com/41234567")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
