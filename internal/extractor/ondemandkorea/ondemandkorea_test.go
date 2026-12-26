package ondemandkorea

import (
	"net/url"
	"testing"
)

func TestOnDemandKoreaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ondemandkorea.com/player/vod/running-man-e700")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для OnDemandKorea")
	}
	payload := []byte(`{"id":"running-man-e700","title":"Running Man E700","duration":5400,"thumbnail":"https://odk.com/t.jpg","sources":[{"url":"https://cdn.odk.com/e700.m3u8","type":"hls"}]}`)
	info, err := ParsePlaybackJSON(payload, "running-man-e700", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Running Man E700" || info.Duration != 5400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
