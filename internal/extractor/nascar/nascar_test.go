package nascar

import (
	"net/url"
	"testing"
)

func TestNascarAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.nascar.com/videos/franchise/race-highlights/daytona-500-final-lap")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"nascar-500","title":"Daytona 500 Final Lap","duration":240,"thumbnail":"https://www.nascar.com/t.jpg","hlsUrl":"https://cdn.nascar.com/500.m3u8"}`)
	info, err := ParseVideoJSON(raw, "daytona-500-final-lap", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "nascar-500" || info.Duration != 240 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
