package cam4

import (
	"net/url"
	"testing"
)

func TestCAM4AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cam4.com/demo_stream")
	if !e.Accept(u) {
		t.Fatal("expected CAM4 URL to be accepted")
	}
	raw := []byte(`{"username":"demo_stream","canUseCDN":true,"cdnURL":"https://cam4-hls.xcdnpro.com/demo_stream/playlist.m3u8","statusMessage":"Live Broadcast"}`)
	info, err := ParseStreamInfoJSON(raw, "demo_stream", u.String())
	if err != nil {
		t.Fatalf("ParseStreamInfoJSON error: %v", err)
	}
	if !info.IsLive || info.Title != "Live Broadcast" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
