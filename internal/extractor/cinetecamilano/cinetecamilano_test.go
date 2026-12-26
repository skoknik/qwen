package cinetecamilano

import (
	"net/url"
	"testing"
)

func TestCinetecaMilanoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.cinetecamilano.it/film/1902")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Milano 1910","description":"Archivio storico","duration":420,"thumbnail":"https://cdn.cinetecamilano.it/1902.jpg","videoUrl":"https://cdn.cinetecamilano.it/1902.mp4"}`
	info, err := ParseFilmJSON(raw, "1902", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Milano 1910" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
