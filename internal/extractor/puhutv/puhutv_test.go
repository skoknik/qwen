package puhutv

import (
	"net/url"
	"testing"
)

func TestPuhuTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://puhutv.com/sahsiyet-1-bolum-izle")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для PuhuTV")
	}
	payload := []byte(`{"data":{"title":"Şahsiyet 1. Bölüm","duration":3900,"flavors":{"hls":"https://cdn.puhutv.com/ep1.m3u8"}}}`)
	info, err := ParseVideoJSON(payload, "sahsiyet-1-bolum", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Şahsiyet 1. Bölüm" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
