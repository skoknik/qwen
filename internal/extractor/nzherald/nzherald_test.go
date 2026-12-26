package nzherald

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nzherald.co.nz/video/news/ABCDEF123456/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"12345","title":"Auckland News","description":"Daily brief","duration":180,"hls":"https://cdn.nzh.co.nz/master.m3u8","mp4":"https://cdn.nzh.co.nz/720.mp4"}`)
	info, err := ParseVideoJSON(sample, "12345", "https://www.nzherald.co.nz/video/news/12345/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Auckland News" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
