package monstercat

import (
	"net/url"
	"testing"
)

func TestMonstercatAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.monstercat.com/release/MCS1401")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Monstercat")
	}
	payload := []byte(`{"Release":{"Id":"rel-1","Title":"Crab Rave","ArtistsTitle":"Noisestorm","CatalogId":"MCS1401"},"Tracks":[{"Id":"tr-1","Title":"Crab Rave","Duration":161}]}`)
	info, err := ParseReleaseJSON(payload, "MCS1401", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Crab Rave" || info.Uploader != "Noisestorm" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
