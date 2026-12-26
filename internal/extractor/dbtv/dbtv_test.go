package dbtv

import (
	"net/url"
	"testing"
)

func TestDBTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.dagbladet.no/video/nyhetsoppdatering-12345")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Nyhetsoppdatering","description":"Dagbladet klipp","duration":145,"poster":"https://cdn.dagbladet.no/p.jpg","hlsUrl":"https://cdn.dagbladet.no/12345.m3u8"}`
	info, err := ParseVideoJSON(raw, "nyhetsoppdatering-12345", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nyhetsoppdatering" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
