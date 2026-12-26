package canalplus

import (
	"net/url"
	"testing"
)

func TestCanalPlusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.canalplus.com/cinema/bande-annonce/h/12345678_50001")
	if !e.Accept(u) {
		t.Fatal("expected canalplus URL to be accepted")
	}
	raw := []byte(`{"ID":"12345678","INFOS":{"TITRAGE":{"TITRE":"Le Film","SOUS_TITRE":"Bande-annonce"},"DESCRIPTION":"Trailer"},"MEDIA":{"IMAGES":{"GRAND":"https://media.canalplus.com/img.jpg"},"VIDEOS":{"HLS":"https://vod.canalplus.com/12345678/master.m3u8"}}}`)
	info, err := ParseVideoJSON(raw, "12345678", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Le Film - Bande-annonce" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
