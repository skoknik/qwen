package pearvideo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pearvideo.com/video_1789012")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoHTML(t *testing.T) {
	html := `<h1 class="video-tt">Short Documentary</h1><script>var srcUrl="https://video.pearvideo.com/mp4/1789012.mp4";</script>`
	info, err := ParseVideoHTML(html, "1789012", "https://www.pearvideo.com/video_1789012")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Short Documentary" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
