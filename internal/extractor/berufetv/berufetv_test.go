package berufetv

import (
	"net/url"
	"testing"
)

func TestBerufeTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://web.arbeitsagentur.de/berufetv/film/1024")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"titel":"Fachinformatiker Anwendungsentwicklung","beschreibung":"Berufsfilm","dauer":420,"vorschaubild":"https://cdn.arbeitsagentur.de/p.jpg","streamUrl":"https://cdn.arbeitsagentur.de/1024.m3u8"}`
	info, err := ParseFilmJSON(raw, "1024", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Fachinformatiker Anwendungsentwicklung" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
