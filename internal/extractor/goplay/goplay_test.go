package goplay

import (
	"net/url"
	"testing"
)

func TestGoPlayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.goplay.be/video/de-mol/de-mol-s12-aflevering-1")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"De Mol Aflevering 1","description":"Vlaamse tv","duration":3420,"posterImage":"https://cdn.goplay.be/p.jpg","manifestUrl":"https://stream.goplay.be/demol_s12e01.m3u8"}`
	info, err := ParseVideoJSON(raw, "de-mol-s12-aflevering-1", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "De Mol Aflevering 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
