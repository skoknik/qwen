package visir

import (
	"net/url"
	"testing"
)

func TestVisirAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.visir.is/k/5f3a8c12-1234-4567-890a-bcdef1234567")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Fréttir Stöðvar 2","description":"Íslenskar fréttir","duration":180,"poster":"https://cdn.visir.is/p.jpg","hlsUrl":"https://cdn.visir.is/5f3a8c12.m3u8"}`
	info, err := ParseVideoJSON(raw, "5f3a8c12-1234-4567-890a-bcdef1234567", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Fréttir Stöðvar 2" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
