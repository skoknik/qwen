package filmarchiv

import (
	"net/url"
	"testing"
)

func TestFilmarchivAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://on.filmarchiv.at/film/wien-1925")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Wien 1925","description":"Historisches Archiv","duration":510,"poster":"https://on.filmarchiv.at/p.jpg","stream_url":"https://on.filmarchiv.at/wien.m3u8"}`
	info, err := ParseFilmJSON(raw, "wien-1925", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Wien 1925" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
