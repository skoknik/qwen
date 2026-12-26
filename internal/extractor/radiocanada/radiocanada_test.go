package radiocanada

import (
	"net/url"
	"testing"
)

func TestRadioCanadaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://ici.radio-canada.ca/media/9012345/telejournal")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Radio-Canada")
	}
	payload := []byte(`{"idMedia":"9012345","title":"Le Telejournal","duration":3600,"thumbnail":"https://rc.ca/t.jpg","url":"https://rcavlive.akamaized.net/9012345.m3u8"}`)
	info, err := ParseValidationJSON(payload, "9012345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Le Telejournal" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
