package tass

import (
	"net/url"
	"testing"
)

func TestTassAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tass.ru/kosmos/18492011")
	if !e.Accept(u) {
		t.Fatal("expected TASS article URL to be accepted")
	}
	html := `<meta property="og:title" content="Запуск ракеты"><script>player({sources: [{"file":"https://cdn.tass.ru/v/18492011_720.mp4","label":"720p"}]});</script>`
	info, err := ParseArticleHTML(html, "18492011", u.String())
	if err != nil {
		t.Fatalf("ParseArticleHTML error: %v", err)
	}
	if info.Title != "Запуск ракеты" || len(info.Formats) != 1 || info.Formats[0].Label != "720p" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
