package kicker

import (
	"net/url"
	"testing"
)

func TestKickerAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.kicker.de/bundesliga-highlights/1023456/video")
	if !e.Accept(u) {
		t.Fatal("expected kicker URL to be accepted")
	}
	raw := []byte(`{"id":"1023456","title":"Bundesliga Highlights","duration":245,"hlsUrl":"https://cdn.kicker.de/1023456/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "1023456", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Bundesliga Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
