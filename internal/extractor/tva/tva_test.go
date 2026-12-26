package tva

import (
	"net/url"
	"testing"
)

func TestTVAAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.qub.ca/tvaplus/tva/le-tva-nouvelles/6354123456")
	if !e.Accept(u) {
		t.Fatal("expected TVA+ URL to be accepted")
	}
	raw := []byte(`{"id":"6354123456","name":"TVA Nouvelles 18h","duration":1800000,"sources":[{"src":"https://manifest.boltdns.net/tva/master.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParseVideoJSON(raw, "6354123456", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "TVA Nouvelles 18h" || info.Duration != 1800 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
