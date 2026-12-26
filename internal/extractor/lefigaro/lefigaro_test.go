package lefigaro

import (
	"net/url"
	"testing"
)

func TestLeFigaroAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.lefigaro.fr/figaro/video/entretien-exclusif-20240520")
	if !e.Accept(u) {
		t.Fatal("expected Le Figaro URL to be accepted")
	}
	raw := []byte(`{"id":"x8abcd","title":"Entretien exclusif","duration":420,"hlsUrl":"https://cdn.lefigaro.fr/x8abcd/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "x8abcd", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Entretien exclusif" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
