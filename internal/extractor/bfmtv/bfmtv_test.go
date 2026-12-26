package bfmtv

import (
	"net/url"
	"testing"
)

func TestBFMTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bfmtv.com/politique/journal-du-soir_VN-202405200123.html")
	if !e.Accept(u) {
		t.Fatal("expected BFMTV URL to be accepted")
	}
	raw := []byte(`{"id":"6351234567","name":"Journal du Soir","duration":180000,"sources":[{"src":"https://manifest.boltdns.net/bfm/master.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParseVideoJSON(raw, "6351234567", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Journal du Soir" || info.Duration != 180 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
