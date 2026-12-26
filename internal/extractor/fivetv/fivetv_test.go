package fivetv

import (
	"net/url"
	"testing"
)

func TestFiveTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.5-tv.ru/news/452100/vypusk-novostej/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Выпуск новостей"><meta property="og:image" content="https://cdn.5-tv.ru/p.jpg"><a data-href="https://cdn.5-tv.ru/video/452100.mp4"></a>`
	info, err := ParsePageHTML(html, "452100", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Выпуск новостей" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
