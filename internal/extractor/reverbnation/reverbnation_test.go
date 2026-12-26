package reverbnation

import (
	"net/url"
	"testing"
)

func TestReverbNationAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.reverbnation.com/indieband/song/34123456-midnight")
	if !e.Accept(u) {
		t.Fatal("expected ReverbNation URL to be accepted")
	}
	raw := []byte(`{"id":34123456,"name":"Midnight Drive","duration":214,"url":"https://gp1.wac.edgecastcdn.net/34123456.mp3","artist":{"name":"Indie Band"}}`)
	info, err := ParseSongJSON(raw, "34123456", u.String())
	if err != nil {
		t.Fatalf("ParseSongJSON error: %v", err)
	}
	if info.Track != "Midnight Drive" || info.Artist != "Indie Band" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
