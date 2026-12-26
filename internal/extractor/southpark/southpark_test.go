package southpark

import (
	"net/url"
	"testing"
)

func TestSouthParkParseFeedJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.southparkstudios.com/episodes/sp101abc/cartman-gets-an-anal-probe-season-1-ep-1")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL southparkstudios.com/episodes/<id>/...")
	}
	raw := []byte(`{"feed":{"title":"S01E01","items":[{"duration":1320,"mediaUrl":"https://sp-vod.akamaized.net/sp101abc/master.m3u8"}]}}`)
	info, err := ParseFeedJSON(raw, "sp101abc", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "S01E01" || info.Series != "South Park" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
