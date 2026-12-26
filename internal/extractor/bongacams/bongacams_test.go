package bongacams

import (
	"net/url"
	"testing"
)

func TestBongaCamsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://bongacams.com/demo_channel")
	if !e.Accept(u) {
		t.Fatal("expected BongaCams URL to be accepted")
	}
	raw := []byte(`{"status":"success","localData":{"videoServerUrl":"//edge01.bcvcdn.com"},"performerData":{"username":"demo_channel","displayName":"Demo Channel"}}`)
	info, err := ParseRoomJSON(raw, "demo_channel", u.String())
	if err != nil {
		t.Fatalf("ParseRoomJSON error: %v", err)
	}
	if !info.IsLive || info.Formats[0].URL != "https://edge01.bcvcdn.com/hls/stream_demo_channel/playlist.m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
