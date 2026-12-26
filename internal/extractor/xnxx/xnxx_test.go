package xnxx

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.xnxx.com/video-abc123/sample")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlayerHTML(t *testing.T) {
	html := `<script>html5player.setVideoTitle('Sample');html5player.setVideoHLS('https://cdn.example.net/master.m3u8');</script>`
	info, err := ParsePlayerHTML(html, "abc123", "https://www.xnxx.com/video-abc123/sample")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
