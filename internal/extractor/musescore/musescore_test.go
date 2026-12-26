package musescore

import (
	"net/url"
	"testing"
)

func TestMuseScoreAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://musescore.com/user/1234/scores/567890")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для MuseScore")
	}
	payload := []byte(`{"info":{"title":"Moonlight Sonata","author":"Beethoven","duration":340,"url":"https://s3.musescore.com/567890.mp3"}}`)
	info, err := ParseScoreJSON(payload, "567890", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Moonlight Sonata" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
