package bostonglobe

import (
	"net/url"
	"testing"
)

func TestBostonGlobeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bostonglobe.com/2024/05/04/metro/harbor-video/")
	if !e.Accept(u) {
		t.Fatal("expected Boston Globe URL to be accepted")
	}
	raw := []byte(`{"id":"6300112233","name":"Boston Harbor Documentary","duration":180000,"sources":[{"src":"https://manifest.boltdns.net/bg/master.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParseVideoJSON(raw, "6300112233", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Boston Harbor Documentary" || info.Duration != 180 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
