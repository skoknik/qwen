package lemonde

import (
	"net/url"
	"testing"
)

func TestLeMondeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.lemonde.fr/international/video/2024/05/12/analyse-geopolitique_6234567_3210.html")
	if !e.Accept(u) {
		t.Fatal("expected Le Monde URL to be accepted")
	}
	raw := []byte(`{"@type":"VideoObject","name":"Analyse géopolitique","contentUrl":"https://cdn.lemonde.fr/video/6234567.m3u8"}`)
	info, err := ParseVideoLDJSON(raw, "6234567", u.String())
	if err != nil {
		t.Fatalf("ParseVideoLDJSON error: %v", err)
	}
	if info.Title != "Analyse géopolitique" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
