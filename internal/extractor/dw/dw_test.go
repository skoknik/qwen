package dw

import (
	"net/url"
	"testing"
)

func TestDWAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dw.com/en/dw-documentary-europe/video-68123456")
	if !e.Accept(u) {
		t.Fatal("expected DW URL to be accepted")
	}
	raw := []byte(`{"data":{"content":{"id":68123456,"title":"DW Documentary","duration":2540,"hlsVideoSrc":"https://dwamdstream102.akamaized.net/68123456/master.m3u8","mp4Sources":[{"url":"https://tvdownloaddw-a.akamaihd.net/68123456_720.mp4","quality":"720p"}]}}}`)
	info, err := ParseVideoJSON(raw, "68123456", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "DW Documentary" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
