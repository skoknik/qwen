package zeenews

import (
	"net/url"
	"testing"
)

func TestZeeNewsAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://zeenews.india.com/video/india/evening-bulletin-2765432.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"2765432","title":"Evening Bulletin","duration":510,"thumbnail":"https://english.cdn.zeenews.com/t.jpg","hlsUrl":"https://cdn.zeenews.com/2765432.m3u8"}`)
	info, err := ParseVideoJSON(raw, "2765432", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Bulletin" || info.Duration != 510 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
