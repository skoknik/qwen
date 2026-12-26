package youporn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.youporn.com/watch/16543210/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaDefinitions(t *testing.T) {
	sample := []byte(`[{"format":"hls","quality":"1080","videoUrl":"https://cdn.example.net/master.m3u8"}]`)
	info, err := ParseMediaDefinitions(sample, "16543210", "https://www.youporn.com/watch/16543210/sample-clip/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
