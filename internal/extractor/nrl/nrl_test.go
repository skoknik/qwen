package nrl

import (
	"net/url"
	"testing"
)

func TestNRLAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.nrl.com/tv/matches/round-1-broncos-v-storm")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"nrl-101","title":"Broncos v Storm Highlights","duration":312,"thumbnail":"https://www.nrl.com/t.jpg","hlsUrl":"https://cdn.nrl.com/101.m3u8"}`)
	info, err := ParseVideoJSON(raw, "round-1-broncos-v-storm", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "nrl-101" || info.Duration != 312 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
