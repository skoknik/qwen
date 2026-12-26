package sportdeutschland

import (
	"net/url"
	"testing"
)

func TestSportdeutschlandAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://sportdeutschland.tv/handball/bundesliga-spieltag-12")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Sportdeutschland.TV")
	}
	payload := []byte(`{"uuid":"sd-12","title":"Handball Bundesliga","duration":5400,"videos":[{"src":"https://cdn.sportdeutschland.tv/12.m3u8"}]}`)
	info, err := ParseAssetJSON(payload, "bundesliga-spieltag-12", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Handball Bundesliga" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
