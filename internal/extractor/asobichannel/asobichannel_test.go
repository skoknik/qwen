package asobichannel

import (
	"net/url"
	"testing"
)

func TestAsobiChannelAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://asobichannel.asobistore.jp/watch/ep9981")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Idolmaster Special","description":"Official stream","duration":2700,"thumbnail":"https://cdn.asobistore.jp/t.jpg","hls_url":"https://cdn.asobistore.jp/ep9981.m3u8"}`
	info, err := ParseVideoJSON(raw, "ep9981", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Idolmaster Special" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
