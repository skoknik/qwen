package popcorntv

import (
	"net/url"
	"testing"
)

func TestPopcornTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cinema.popcorntv.it/guarda/il-film/12345")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для PopcornTV")
	}
	html := `<meta property="og:title" content="Il Film"><meta property="og:image" content="https://popcorntv.it/i.jpg"><script>{"contentUrl":"https://cdn.popcorntv.it/12345.m3u8"}</script>`
	info, err := ParsePageHTML(html, "12345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Il Film" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
