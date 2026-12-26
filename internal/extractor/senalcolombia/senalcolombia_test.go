package senalcolombia

import (
	"net/url"
	"testing"
)

func TestSenalColombiaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.senalcolombia.tv/documental/amazonia-viva")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"sc-12","title":"Amazonia Viva","duration":3120,"thumbnail":"https://www.senalcolombia.tv/i.jpg","streamUrl":"https://cdn.senalcolombia.tv/12.m3u8"}`)
	info, err := ParseVideoJSON(raw, "amazonia-viva", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "sc-12" || info.Duration != 3120 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
