package azmedien

import (
	"net/url"
	"testing"
)

func TestAZMedienAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.telezueri.ch/zuerinews/hauptausgabe-158901234")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"158901234","title":"ZueriNews","lead":"Aktuell","duration":900,"poster":"https://www.telezueri.ch/p.jpg","hlsUrl":"https://cdn.azmedien.ch/158901234.m3u8"}`)
	info, err := ParseVideoJSON(raw, "158901234", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "ZueriNews" || info.Duration != 900 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
