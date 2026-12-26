package philharmoniedeparis

import (
	"net/url"
	"testing"
)

func TestPhilharmonieAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://live.philharmoniedeparis.fr/concert/1032066/orchestre-de-paris.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Orchestre de Paris — Mahler","description":"Symphony No. 5","duration":4200,"poster":"https://live.philharmoniedeparis.fr/p.jpg","files":{"desktop":{"file":"https://cdn.philharmoniedeparis.fr/1032066.m3u8"}}}`
	info, err := ParsePlaylistJSON(raw, "1032066", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Orchestre de Paris — Mahler" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
