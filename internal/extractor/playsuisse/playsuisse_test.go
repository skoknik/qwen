package playsuisse

import (
	"net/url"
	"testing"
)

func TestPlaySuisseAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.playsuisse.ch/watch/763211")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Play Suisse")
	}
	payload := []byte(`{"id":"763211","name":"Alpine Film","duration":5100,"medias":[{"type":"HLS","url":"https://cdn.playsuisse.ch/763211.m3u8"}]}`)
	info, err := ParseAssetJSON(payload, "763211", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Alpine Film" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
