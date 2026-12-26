package hbo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hbo.com/video/the-last-of-us/seasons/season-1/videos/official-trailer")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"tlou-s1-trailer","title":"Official Trailer","summary":"Season 1 preview","duration":145,"imageUrl":"https://hbo.com/thumb.jpg","streams":{"hls":"https://cdn.hbo.com/master.m3u8","mp4":"https://cdn.hbo.com/720.mp4"}}`)
	info, err := ParseVideoJSON(sample, "official-trailer", "https://www.hbo.com/video/official-trailer")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Official Trailer" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
