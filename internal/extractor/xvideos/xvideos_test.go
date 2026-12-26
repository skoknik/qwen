package xvideos

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.xvideos.com/video.abc12345/sample-clip")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlayerHTML(t *testing.T) {
	html := `<script>html5player.setVideoTitle('Sample Stream');html5player.setVideoHLS('https://cdn.example.net/hls.m3u8');html5player.setVideoUrlHigh('https://cdn.example.net/hd.mp4');</script>`
	info, err := ParsePlayerHTML(html, "abc12345", "https://www.xvideos.com/video.abc12345/sample-clip")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
