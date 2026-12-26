package seznamzpravy

import (
	"net/url"
	"testing"
)

func TestSeznamZpravyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.seznamzpravy.cz/clanek/domaci-reportaz-250123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Seznam Zprávy")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Domácí reportáž","thumbnailUrl":"https://d15-a.sdn.cz/t.jpg","contentUrl":"https://d15-a.sdn.cz/250123.m3u8"}</script>`)
	info, err := ParseArticleHTML(html, "250123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Domácí reportáž" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
