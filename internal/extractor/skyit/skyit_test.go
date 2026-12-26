package skyit

import (
	"net/url"
	"testing"
)

func TestSkyItAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.sky.it/sport/calcio/video/serie-a-highlights-912345")
	if !e.Accept(u) {
		t.Fatal("expected Sky Italia URL to be accepted")
	}
	raw := []byte(`{"asset_id":912345,"title":"Serie A Highlights","duration_sec":215,"streaming_url":"https://cdn.sky.it/912345/master.m3u8","web_hd_url":"https://cdn.sky.it/912345_hd.mp4"}`)
	info, err := ParseVideoJSON(raw, "912345", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Serie A Highlights" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
