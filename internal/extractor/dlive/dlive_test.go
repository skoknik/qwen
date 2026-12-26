package dlive

import (
	"net/url"
	"testing"
)

func TestDLiveParseGraphQLJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://dlive.tv/p/streamer+abc123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL dlive.tv/p/<permlink>")
	}
	raw := []byte(`{"data":{"pastBroadcast":{"permlink":"streamer+abc123","title":"Retro Speedrun","length":4200,"playbackUrl":"https://playback.prd.dlive.tv/h264/abc123/playlist.m3u8","creator":{"displayname":"SpeedRunner"}}}}`)
	info, err := ParseGraphQLJSON(raw, "streamer+abc123", u.String())
	if err != nil {
		t.Fatalf("ParseGraphQLJSON: %v", err)
	}
	if info.Title != "Retro Speedrun" || info.Duration != 4200 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
