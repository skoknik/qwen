package tfo

import (
	"net/url"
	"testing"
)

func TestTFOAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tfo.org/regarder/documentaire/00234567")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для TFO")
	}
	payload := []byte(`{"id":"00234567","title":"Documentaire Ontario","duration":2800,"poster_url":"https://tfo.org/p.jpg","hls_url":"https://cdn.tfo.org/00234567.m3u8"}`)
	info, err := ParseVideoJSON(payload, "00234567", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Documentaire Ontario" || info.Duration != 2800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
