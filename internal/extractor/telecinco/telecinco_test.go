package telecinco

import (
	"net/url"
	"testing"
)

func TestTelecincoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.telecinco.es/informativos/nacional/noticia_18_3214567.html")
	if !e.Accept(u) {
		t.Fatal("expected Telecinco URL to be accepted")
	}
	raw := []byte(`{"id":"18_3214567","title":"Informativos Telecinco","duration":185,"locations":[{"ogc":"es","url":"https://mds.mediaset.es/18_3214567/master.m3u8"}]}`)
	info, err := ParseMMCJSON(raw, "18_3214567", u.String())
	if err != nil {
		t.Fatalf("ParseMMCJSON error: %v", err)
	}
	if info.Title != "Informativos Telecinco" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
