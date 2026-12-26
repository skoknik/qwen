package lbry

import (
	"net/url"
	"testing"
)

func TestLBRYParseResolve(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://odysee.com/@veritasium:f/video-slug:a")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL odysee.com/@channel/video:id")
	}
	raw := []byte(`{"result":{"lbry://@veritasium#f/video-slug#a":{"claim_id":"abcd1234","name":"video-slug","signing_channel":{"name":"@veritasium"},"value":{"title":"Physics Demo","video":{"duration":600,"width":1920,"height":1080},"source":{"sd_hash":"deadbeef"}}}}}`)
	info, err := ParseResolveJSON(raw, "lbry://@veritasium#f/video-slug#a", u.String())
	if err != nil {
		t.Fatalf("ParseResolveJSON: %v", err)
	}
	if info.Title != "Physics Demo" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
