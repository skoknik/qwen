package tv5unis

import (
	"net/url"
	"testing"
)

func TestTV5UnisAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.tv5unis.ca/videos/chroniques-du-nord")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"tv5u-33","title":"Chroniques du Nord","synopsis":"Documentaire","duration":2640,"thumbnail":"https://img.tv5unis.ca/33.jpg","hlsUrl":"https://cdn.tv5unis.ca/33.m3u8"}`)
	info, err := ParseVideoJSON(raw, "chroniques-du-nord", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tv5u-33" || info.Duration != 2640 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
