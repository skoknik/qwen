package nick

import (
	"net/url"
	"testing"
)

func TestNickParseFeedJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nick.com/videos/spongebob-clip-01")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nick.com/videos/<id>")
	}
	raw := []byte(`{"feed":{"title":"SpongeBob Clip","items":[{"duration":180,"mediaUrl":"https://nick-vod.akamaized.net/clip01/master.m3u8"}]}}`)
	info, err := ParseFeedJSON(raw, "spongebob-clip-01", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "SpongeBob Clip" || info.Duration != 180 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
