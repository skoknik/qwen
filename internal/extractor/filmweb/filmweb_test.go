package filmweb

import (
	"net/url"
	"testing"
)

func TestFilmwebAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.filmweb.pl/video/Zwiastun/nr+1-65432")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Filmweb")
	}
	payload := []byte(`{"id":65432,"title":"Zwiastun nr 1","duration":145,"poster":"https://fwcdn.pl/p.jpg","sources":[{"resolution":"1080p","path":"https://cdn.filmweb.pl/65432_1080.mp4"}]}`)
	info, err := ParseVideoJSON(payload, "65432", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Zwiastun nr 1" || info.Duration != 145 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
