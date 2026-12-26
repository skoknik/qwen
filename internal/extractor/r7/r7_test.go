package r7

import (
	"net/url"
	"testing"
)

func TestR7AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.r7.com/video/i/5f1a2b3c4d5e6f7a8b9c0d1e")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для R7")
	}
	payload := []byte(`{"_id":"5f1a2b3c4d5e6f7a8b9c0d1e","title":"Jornal da Record","media_duration":410,"thumb":"https://r7.com/t.jpg","media_url_hls":"https://cdn.r7.com/master.m3u8"}`)
	info, err := ParseVideoJSON(payload, "5f1a2b3c4d5e6f7a8b9c0d1e", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Jornal da Record" || info.Duration != 410 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
