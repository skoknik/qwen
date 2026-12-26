package tvo

import (
	"net/url"
	"testing"
)

func TestTVOAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvo.org/video/documentaries/ontario-wild")
	if !e.Accept(u) {
		t.Fatal("expected TVO URL to be accepted")
	}
	raw := []byte(`{"id":"6312345678","name":"Ontario Wild","duration":1800000,"sources":[{"src":"https://manifest.prod.boltdns.net/tvo/master.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParseBrightcoveJSON(raw, "6312345678", u.String())
	if err != nil {
		t.Fatalf("ParseBrightcoveJSON error: %v", err)
	}
	if info.Title != "Ontario Wild" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
