package ilpost

import (
	"net/url"
	"testing"
)

func TestIlPostAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ilpost.it/episodes/morning-rassegna-stampa/")
	if !e.Accept(u) {
		t.Fatal("expected Il Post URL to be accepted")
	}
	raw := []byte(`{"props":{"pageProps":{"episode":{"id":4512,"title":"Morning Rassegna","milliseconds":1500000,"episode_raw_url":"https://audio.ilpost.it/4512.mp3"}}}}`)
	info, err := ParseEpisodeJSON(raw, "morning-rassegna-stampa", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "Morning Rassegna" || info.Duration != 1500 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
