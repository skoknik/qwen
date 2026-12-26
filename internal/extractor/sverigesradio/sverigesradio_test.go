package sverigesradio

import (
	"net/url"
	"testing"
)

func TestSverigesRadioAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://sverigesradio.se/avsnitt/2345678")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Sveriges Radio")
	}
	payload := []byte(`{"audioUrl":"https://sverigesradio.se/topsy/ljudfil/2345678.m4a","title":"Ekot Nyheter","duration":1200}`)
	info, err := ParseAudioJSON(payload, "2345678", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Ekot Nyheter" || info.Duration != 1200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
