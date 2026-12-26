package meipai

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.meipai.com/media/123456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaHTML(t *testing.T) {
	html := `<meta property="og:title" content="Dance Clip"><div data-video="https://mvvideo.meitudata.com/123456789.mp4"></div>`
	info, err := ParseMediaHTML(html, "123456789", "https://www.meipai.com/media/123456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Dance Clip" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
