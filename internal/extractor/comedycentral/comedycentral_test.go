package comedycentral

import (
	"net/url"
	"testing"
)

func TestComedyCentralParseFeedJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.cc.com/video-clips/xyz987/daily-show-monologue")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cc.com/video-clips/<id>/...")
	}
	raw := []byte(`{"feed":{"title":"Daily Show Monologue","items":[{"duration":510,"mediaUrl":"https://cc-vod.akamaized.net/xyz987/master.m3u8"}]}}`)
	info, err := ParseFeedJSON(raw, "xyz987", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "Daily Show Monologue" || info.Duration != 510 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
