package brightcove

import (
	"net/url"
	"testing"
)

func TestBrightcoveParsePlaybackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://players.brightcove.net/1234567890001/default_default/index.html?videoId=6345678901112")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL players.brightcove.net/<account>/...?videoId=...")
	}
	raw := []byte(`{"id":"6345678901112","name":"Product Keynote","duration":425000,"sources":[{"src":"https://manifest.prod.boltdns.net/master.m3u8","type":"application/x-mpegURL"},{"src":"https://cf.boltdns.net/video.mp4","container":"MP4","width":1920,"height":1080,"avg_bitrate":4500000}]}`)
	info, err := ParsePlaybackJSON(raw, "6345678901112", u.String())
	if err != nil {
		t.Fatalf("ParsePlaybackJSON: %v", err)
	}
	if info.Title != "Product Keynote" || info.Duration != 425 || len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
