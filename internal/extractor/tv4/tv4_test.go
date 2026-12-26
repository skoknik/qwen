package tv4

import (
	"net/url"
	"testing"
)

func TestTV4AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tv4play.se/video/a1b2c3d4e5f60708")
	if !e.Accept(u) {
		t.Fatal("expected tv4play URL to be accepted")
	}
	raw := []byte(`{"metadata":{"title":"Nyheterna","seriesTitle":"TV4 Nyheterna","duration":1200},"playbackItem":{"manifestUrl":"https://vod.a2d.tv/tv4/master.m3u8","type":"hls"}}`)
	info, err := ParsePlaybackJSON(raw, "a1b2c3d4e5f60708", u.String())
	if err != nil {
		t.Fatalf("ParsePlaybackJSON error: %v", err)
	}
	if info.Title != "Nyheterna" || info.Series != "TV4 Nyheterna" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
