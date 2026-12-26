package aitube

import (
	"net/url"
	"testing"
)

func TestAitubeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://aitube.kz/video?id=0a1b2c3d-4e5f-6789")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Aitube")
	}
	payload := []byte(`{"id":"0a1b2c3d-4e5f-6789","title":"Almaty Mountains","duration":620,"poster":"https://aitube.kz/p.jpg","channel":{"name":"QazaqTravel"},"hls_url":"https://cdn.aitube.kz/0a1b.m3u8"}`)
	info, err := ParseVideoJSON(payload, "0a1b2c3d-4e5f-6789", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Almaty Mountains" || info.Uploader != "QazaqTravel" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
