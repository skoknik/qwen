package ertgr

import (
	"net/url"
	"testing"
)

func TestERTGRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ertflix.gr/vod/vod.123456-documentary")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для ERTFLIX")
	}
	payload := []byte(`{"Title":"Greek Documentary","DurationSeconds":3100,"MediaFiles":[{"RoleName":"main","Formats":[{"Url":"https://cdn.ertflix.gr/vod.m3u8","Protocol":"HLS"}]}]}`)
	info, err := ParseAcquireJSON(payload, "vod.123456-documentary", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Greek Documentary" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
