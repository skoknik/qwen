package stripchat

import (
	"net/url"
	"testing"
)

func TestStripchatAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://stripchat.com/stream_user")
	if !e.Accept(u) {
		t.Fatal("expected Stripchat URL to be accepted")
	}
	raw := []byte(`{"user":{"user":{"id":1001,"username":"stream_user","status":"public"}},"cam":{"streamName":"1001","viewServers":{"flashphoner-hls":"b-hls-01"}}}`)
	info, err := ParseCamJSON(raw, "stream_user", u.String())
	if err != nil {
		t.Fatalf("ParseCamJSON error: %v", err)
	}
	if !info.IsLive || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
