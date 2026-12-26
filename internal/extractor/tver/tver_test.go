package tver

import (
	"net/url"
	"testing"
)

func TestTVerParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tver.jp/episodes/epabc12345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tver.jp/episodes/ep...")
	}
	raw := []byte(`{"id":"epabc12345","title":"Episode 1","seriesTitle":"Tokyo Drama","video":{"hlsUrl":"https://cdn.tver.jp/epabc12345/master.m3u8"}}`)
	info, err := ParseEpisodeJSON(raw, "epabc12345", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "Episode 1" || info.Series != "Tokyo Drama" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
