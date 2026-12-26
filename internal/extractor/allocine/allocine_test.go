package allocine

import (
	"net/url"
	"testing"
)

func TestAlloCineAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.allocine.fr/video/player_gen_cmedia=19598765&cfilm=12345.html")
	if !e.Accept(u) {
		t.Fatal("expected AlloCiné URL to be accepted")
	}
	raw := []byte(`{"videos":[{"id":19598765,"title":"Bande-annonce VF","duration":142,"sources":{"high":"https://fr.vid.web.acsta.net/19598765_hd.mp4","standard":"https://fr.vid.web.acsta.net/19598765_sd.mp4"}}]}`)
	info, err := ParseModelJSON(raw, "19598765", u.String())
	if err != nil {
		t.Fatalf("ParseModelJSON error: %v", err)
	}
	if info.Title != "Bande-annonce VF" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
