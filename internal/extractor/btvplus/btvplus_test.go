package btvplus

import (
	"net/url"
	"testing"
)

func TestBTVPlusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://btvplus.bg/produkt/predavaniya/54321/btv-novinite")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для bTV Plus")
	}
	payload := []byte(`{"info":{"title":"bTV Новините","duration":2400,"poster":"https://btvplus.bg/p.jpg","hls":"https://cdn.btvplus.bg/vod/stream.m3u8"}}`)
	info, err := ParsePlayerJSON(payload, "54321", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "bTV Новините" || info.Duration != 2400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
