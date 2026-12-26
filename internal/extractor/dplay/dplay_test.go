package dplay

import (
	"net/url"
	"testing"
)

func TestDplayAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.discoveryplus.com/video/planet-earth/episode-1")
	if !e.Accept(u) {
		t.Fatal("expected discoveryplus URL to be accepted")
	}
	raw := []byte(`{"data":{"id":"dp-101","attributes":{"name":"Planet Earth Ep 1","videoDuration":2700000,"showName":"Planet Earth","streaming":[{"type":"hls","url":"https://cdn.dplay.com/dp-101/master.m3u8"},{"type":"dash","url":"https://cdn.dplay.com/dp-101/manifest.mpd"}]}}}`)
	info, err := ParsePlaybackJSON(raw, "dp-101", u.String())
	if err != nil {
		t.Fatalf("ParsePlaybackJSON error: %v", err)
	}
	if info.Title != "Planet Earth Ep 1" || info.Duration != 2700 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
