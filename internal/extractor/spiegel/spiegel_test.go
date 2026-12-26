package spiegel

import (
	"net/url"
	"testing"
)

func TestSpiegelAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.spiegel.de/politik/spiegel-tv-reportage-a-12345678-1234-1234-1234-123456789abc")
	if !e.Accept(u) {
		t.Fatal("expected Spiegel URL to be accepted")
	}
	raw := []byte(`{"title":"SPIEGEL TV Reportage","playlist":[{"mediaid":"SpTv1234","title":"SPIEGEL TV Reportage","duration":960,"sources":[{"file":"https://cdn.jwplayer.com/manifests/SpTv1234.m3u8","type":"application/vnd.apple.mpegurl","width":1920,"height":1080}]}]}`)
	info, err := ParseJWJSON(raw, "SpTv1234", u.String())
	if err != nil {
		t.Fatalf("ParseJWJSON error: %v", err)
	}
	if info.Title != "SPIEGEL TV Reportage" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
