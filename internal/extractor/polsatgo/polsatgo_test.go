package polsatgo

import (
	"net/url"
	"testing"
)

func TestPolsatGoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://polsatgo.pl/wideo/seriale/0123456789abcdef0123456789abcdef")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"result":{"title":"Wydarzenia","description":"Serwis informacyjny","duration":1500,"thumbnail":"https://cdn.polsatgo.pl/t.jpg","sources":[{"src":"https://cdn.polsatgo.pl/vid.m3u8","format":"hls"}]}}`
	info, err := ParseMediaJSON(raw, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Wydarzenia" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
