package onet

import (
	"net/url"
	"testing"
)

func TestOnetAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://wiadomosci.onet.pl/kraj/wywiad-dnia/abc1234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Onet")
	}
	payload := []byte(`{"result":{"0":{"meta":{"title":"Wywiad dnia","length":620},"formats":{"wideo":{"mp4":[{"url":"https://cdn.onet.pl/v.mp4","vertical_resolution":1080}]}}}}}`)
	info, err := ParseAssetJSON(payload, "abc1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Wywiad dnia" || info.Duration != 620 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
