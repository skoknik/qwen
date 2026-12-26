package eplus

import (
	"net/url"
	"testing"
)

func TestEplusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://live.eplus.jp/ex/player?ib=AbCdEfGhIjKlMnOp")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для e+ Streaming+")
	}
	payload := []byte(`{"id":"ep-01","event_name":"Budokan Live 2026","poster":"https://eplus.jp/p.jpg","channels":["https://stream.eplus.jp/ep01/master.m3u8"]}`)
	info, err := ParseAppJSON(payload, "AbCdEfGhIjKlMnOp", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Budokan Live 2026" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
