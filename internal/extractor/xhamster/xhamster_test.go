package xhamster

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://xhamster.com/videos/sample-video-xh12345")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseInitialsJSON(t *testing.T) {
	sample := []byte(`{"videoModel":{"idHashSlug":"xh12345","title":"Sample Video","duration":310,"thumbURL":"https://cdn.example.net/t.jpg","sources":{"mp4":{"720p":"https://cdn.example.net/720.mp4"}}},"xplayerSettings":{"sources":{"hls":{"h264":{"url":"https://cdn.example.net/master.m3u8"}}}}}`)
	info, err := ParseInitialsJSON(sample, "xh12345", "https://xhamster.com/videos/sample-video-xh12345")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
