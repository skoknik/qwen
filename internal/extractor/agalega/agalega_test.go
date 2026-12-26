package agalega

import (
	"net/url"
	"testing"
)

func TestAGalegaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.agalega.gal/videos/194820-telexornal")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"194820","title":"Telexornal","duration":1800,"thumbnail":"https://agalega.gal/t.jpg","hlsUrl":"https://cdn.agalega.gal/194820.m3u8"}`)
	info, err := ParseVideoJSON(raw, "194820", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Telexornal" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
