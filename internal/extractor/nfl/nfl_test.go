package nfl

import (
	"net/url"
	"testing"
)

func TestNFLParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nfl.com/videos/week-12-highlights")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nfl.com/videos/...")
	}
	raw := []byte(`{"id":"nfl7788","title":"Week 12 Highlights","duration":610,"playbackUrl":"https://vod.nfl.com/nfl7788/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "week-12-highlights", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Week 12 Highlights" || info.Duration != 610 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
