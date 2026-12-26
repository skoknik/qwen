package sky

import (
	"net/url"
	"testing"
)

func TestSkyParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://news.sky.com/video/live-briefing-13123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL news.sky.com/video/...")
	}
	html := []byte(`<div data-video-id="skyvid123"></div><script type="application/ld+json">{"name":"Sky Briefing","contentUrl":"https://cdn.sky.com/skyvid123.m3u8"}</script>`)
	info, err := ParsePage(html, u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.ID != "skyvid123" || info.Title != "Sky Briefing" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
