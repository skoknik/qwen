package croatianfilm

import (
	"net/url"
	"testing"
)

func TestCroatianFilmAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://croatian.film/en/films/345")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Kratki film"><meta property="og:image" content="https://croatian.film/t.jpg"><video data-src="https://cdn.croatian.film/345/master.m3u8"></video>`
	info, err := ParsePageHTML(html, "345", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Kratki film" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
