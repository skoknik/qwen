package hotstar

import (
	"net/url"
	"testing"
)

func TestHotstarParsePlaybackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.hotstar.com/in/sports/cricket/match-highlights/1260123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL hotstar.com/.../<10-digit-id>")
	}
	raw := []byte(`{"data":{"title":"Cricket Highlights","duration":720,"playBackSets":[{"playbackUrl":"https://hses.akamaized.net/1260123456/master.m3u8","tagsCombination":"container:hls"}]}}`)
	info, err := ParsePlaybackJSON(raw, "1260123456", u.String())
	if err != nil {
		t.Fatalf("ParsePlaybackJSON: %v", err)
	}
	if info.Title != "Cricket Highlights" || info.Duration != 720 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
