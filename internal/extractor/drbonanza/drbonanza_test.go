package drbonanza

import (
	"net/url"
	"testing"
)

func TestDRBonanzaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.dr.dk/bonanza/serie/154/matador/40312/matador-01")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<div data-asset='{"AssetTitle":"Matador 01","Description":"Klassisk serie","Duration":3600,"Image":"https://www.dr.dk/t.jpg","Files":[{"Location":"https://vodfiles.dr.dk/bonanza/40312.mp4","Type":"VideoHigh"}]}'></div>`
	info, err := ParsePageHTML(html, "40312", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Matador 01" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
