package biobiochiletv

import (
	"net/url"
	"testing"
)

func TestBioBioChileTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.biobiochile.cl/biobiotv/notas/2024/04/12/entrevista.shtml")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для BioBioChile TV")
	}
	html := []byte(`<meta property="og:title" content="Entrevista BioBio"><meta property="og:image" content="https://media.biobiochile.cl/img.jpg"><source src="https://cdn.biobiochile.cl/vod/clip.m3u8">`)
	info, err := ParsePageHTML(html, "2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Entrevista BioBio" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
