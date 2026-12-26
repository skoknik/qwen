package tv5mondeplus

import (
	"net/url"
	"testing"
)

func TestTV5MondePlusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tv5mondeplus.com/fr/player/12345_abc")
	if !e.Accept(u) {
		t.Fatal("expected tv5mondeplus URL to be accepted")
	}
	raw := []byte(`{"id":"12345_abc","title":"Documentaire","duration":3120,"poster":"https://img.tv5mondeplus.com/p.jpg","streams":[{"type":"hls","url":"https://vod.tv5mondeplus.com/12345/master.m3u8"}]}`)
	info, err := ParseAssetJSON(raw, "12345_abc", u.String())
	if err != nil {
		t.Fatalf("ParseAssetJSON error: %v", err)
	}
	if info.Title != "Documentaire" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
