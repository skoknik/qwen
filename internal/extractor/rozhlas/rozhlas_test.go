package rozhlas

import (
	"net/url"
	"testing"
)

func TestRozhlasAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mujrozhlas.cz/ranni-plus-918273")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Rozhlas")
	}
	payload := []byte(`{"data":{"id":"918273","attributes":{"title":"Ranni Plus","asset":{"url":"https://rozhlas.cz/a.jpg"},"audioLinks":[{"url":"https://croaod.cz/918273.mp3","variant":"mp3","bitrate":128,"duration":1500}]}}}`)
	info, err := ParseEpisodeJSON(payload, "918273", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Ranni Plus" || info.Duration != 1500 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
