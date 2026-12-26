package nfb

import (
	"net/url"
	"testing"
)

func TestNFBAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nfb.ca/film/neighbours_voisins/")
	if !e.Accept(u) {
		t.Fatal("expected NFB URL to be accepted")
	}
	raw := []byte(`{"id":"neighbours_voisins","title":"Neighbours","director":"Norman McLaren","duration":490,"hls_url":"https://cdn.nfb.ca/neighbours/master.m3u8"}`)
	info, err := ParseFilmJSON(raw, "neighbours_voisins", u.String())
	if err != nil {
		t.Fatalf("ParseFilmJSON error: %v", err)
	}
	if info.Title != "Neighbours" || info.Uploader != "Norman McLaren" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
