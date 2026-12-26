package weverse

import (
	"net/url"
	"testing"
)

func TestWeverseParsePostJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://weverse.io/bts/live/4-156789012")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL weverse.io/<artist>/live/<id>")
	}
	raw := []byte(`{"postId":"4-156789012","title":"Live Q&A","author":{"profileName":"Artist"},"extension":{"video":{"playTime":1840,"playInfo":{"hlsUrl":"https://weverse-vod.akamaized.net/4-156789012/master.m3u8"}}}}`)
	info, err := ParsePostJSON(raw, "4-156789012", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON: %v", err)
	}
	if info.Title != "Live Q&A" || info.Duration != 1840 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
