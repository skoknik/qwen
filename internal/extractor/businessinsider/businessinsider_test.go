package businessinsider

import (
	"net/url"
	"testing"
)

func TestBusinessInsiderAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.businessinsider.com/how-microchips-are-made-2024-5")
	if !e.Accept(u) {
		t.Fatal("expected Business Insider URL to be accepted")
	}
	raw := []byte(`{"title":"How Microchips Are Made","playlist":[{"mediaid":"AbCd1234","title":"How Microchips Are Made","duration":480,"sources":[{"file":"https://cdn.jwplayer.com/manifests/AbCd1234.m3u8","type":"application/vnd.apple.mpegurl","width":1920,"height":1080}]}]}`)
	info, err := ParseJWJSON(raw, "AbCd1234", u.String())
	if err != nil {
		t.Fatalf("ParseJWJSON error: %v", err)
	}
	if info.Title != "How Microchips Are Made" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
