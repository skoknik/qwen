package eltrecetv

import (
	"net/url"
	"testing"
)

func TestElTreceTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.eltrecetv.com.ar/telenoche/emision-central_123456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для El Trece TV")
	}
	payload := []byte(`{"id":"et-123456","title":"Telenoche Central","duration":2400,"poster":"https://eltrecetv.com.ar/p.jpg","m3u8_url":"https://cdn.vodgc.net/et-123456.m3u8"}`)
	info, err := ParsePlayerJSON(payload, "et-123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Telenoche Central" || info.Duration != 2400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
