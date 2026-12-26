package thesun

import (
	"net/url"
	"testing"
)

func TestTheSunAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.thesun.co.uk/news/27890123/dramatic-rescue-video/")
	if !e.Accept(u) {
		t.Fatal("expected The Sun URL to be accepted")
	}
	raw := []byte(`{"id":"6345678901","name":"Dramatic Rescue","duration":74000,"sources":[{"src":"https://manifest.boltdns.net/sun/master.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParseVideoJSON(raw, "6345678901", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Dramatic Rescue" || info.Duration != 74 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
