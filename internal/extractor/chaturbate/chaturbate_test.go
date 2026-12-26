package chaturbate

import (
	"net/url"
	"testing"
)

func TestChaturbateAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://chaturbate.com/test_broadcaster/")
	if !e.Accept(u) {
		t.Fatal("expected Chaturbate URL to be accepted")
	}
	raw := []byte(`{"broadcaster_username":"test_broadcaster","room_title":"Live Room","room_status":"public","hls_source":"https://edge1.stream.highwebmedia.com/live-hls/amlst:test/playlist.m3u8"}`)
	info, err := ParseContextJSON(raw, "test_broadcaster", u.String())
	if err != nil {
		t.Fatalf("ParseContextJSON error: %v", err)
	}
	if !info.IsLive || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
