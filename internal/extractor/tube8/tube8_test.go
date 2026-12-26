package tube8

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tube8.com/cat/sample-clip/98765432/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseFlashvarsJSON(t *testing.T) {
	sample := []byte(`{"video_title":"Sample Stream","video_duration":240,"image_url":"https://cdn.example.net/t.jpg","mediaDefinition":[{"format":"hls","quality":"720","videoUrl":"https://cdn.example.net/master.m3u8"}]}`)
	info, err := ParseFlashvarsJSON(sample, "98765432", "https://www.tube8.com/cat/sample-clip/98765432/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || info.Title != "Sample Stream" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
