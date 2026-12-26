package masters

import (
	"net/url"
	"testing"
)

func TestMastersAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.masters.com/en_US/watch/2026-04-12/final-round-recap.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"m-2026","title":"Final Round Recap","duration":480,"poster":"https://www.masters.com/p.jpg","hls":"https://cdn.masters.com/2026.m3u8"}`)
	info, err := ParseVideoJSON(raw, "final-round-recap", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "m-2026" || info.Duration != 480 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
