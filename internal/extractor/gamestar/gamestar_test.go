package gamestar

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gamestar.de/videos/test-review,128456.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true для GameStar URL")
	}
	bad, _ := url.Parse("https://www.gamestar.de/artikel/news.html")
	if e.Accept(bad) {
		t.Fatal("ожидалось Accept=false для статьи")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"title":"RPG Review","description":"Full test","duration":420.5,"thumbnail":"https://img.gamestar.de/t.jpg","streams":[{"label":"1080p","url":"https://cdn.gamestar.de/1080.mp4","height":1080},{"label":"720p","url":"https://cdn.gamestar.de/720.mp4","height":720}]}`)
	info, err := ParseVideoJSON(sample, "128456", "https://www.gamestar.de/videos/test-review,128456.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "RPG Review" || len(info.Formats) != 2 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
