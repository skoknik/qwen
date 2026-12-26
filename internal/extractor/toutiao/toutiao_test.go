package toutiao

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.toutiao.com/video/7234567890123456789/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseInfoJSON(t *testing.T) {
	sample := []byte(`{"data":{"title":"Tech Review","duration":180,"poster_url":"https://p.toutiao.com/p.jpg","video_url":"https://v.toutiao.com/720.mp4","source":"TechMedia"}}`)
	info, err := ParseInfoJSON(sample, "7234567890123456789", "https://www.toutiao.com/video/7234567890123456789/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Tech Review" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
