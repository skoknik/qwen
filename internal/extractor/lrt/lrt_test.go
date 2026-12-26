package lrt

import (
	"net/url"
	"testing"
)

func TestLRTAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.lrt.lt/mediateka/irasas/2000284912/panorama")
	if !e.Accept(u) {
		t.Fatal("expected LRT URL to be accepted")
	}
	raw := []byte(`{"title":"Panorama","content":"Vakaro žinios","playlist_item":{"file":"https://vod.lrt.lt/vod/2000284912/master.m3u8","image":"https://www.lrt.lt/img/2000284912.jpg","duration":2400}}`)
	info, err := ParseMediaJSON(raw, "2000284912", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Panorama" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
