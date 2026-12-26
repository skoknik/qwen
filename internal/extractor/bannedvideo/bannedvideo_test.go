package bannedvideo

import (
	"net/url"
	"testing"
)

func TestBannedVideoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://banned.video/watch?id=6654321098abcdef01234567")
	if !e.Accept(u) {
		t.Fatal("expected Banned.video URL to be accepted")
	}
	raw := []byte(`{"data":{"getVideo":{"_id":"6654321098abcdef01234567","title":"Broadcast Clip","videoDuration":615,"streamUrl":"https://cdn.banned.video/6654321098abcdef01234567/master.m3u8","channel":{"title":"Studio"}}}}`)
	info, err := ParseGraphQLJSON(raw, "6654321098abcdef01234567", u.String())
	if err != nil {
		t.Fatalf("ParseGraphQLJSON error: %v", err)
	}
	if info.Title != "Broadcast Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
