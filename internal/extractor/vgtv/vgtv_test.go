package vgtv

import (
	"net/url"
	"testing"
)

func TestVGTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.vgtv.no/video/285123/nyheter-i-dag")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для VGTV")
	}
	payload := []byte(`{"id":285123,"title":"Nyheter i dag","duration":320000,"images":{"main":"https://vgtv.no/i.jpg"},"streamUrls":{"hls":"https://cdn.vgtv.no/285123.m3u8"}}`)
	info, err := ParseAssetJSON(payload, "285123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Nyheter i dag" || info.Duration != 320 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
