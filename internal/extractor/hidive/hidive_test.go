package hidive

import (
	"net/url"
	"testing"
)

func TestHiDiveParseVODJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.hidive.com/video/589123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL hidive.com/video/<id>")
	}
	raw := []byte(`{"title":"Episode 1","duration":1440,"hlsUrl":"https://cdn.hidive.com/589123/master.m3u8"}`)
	info, err := ParseVODJSON(raw, "589123", u.String())
	if err != nil {
		t.Fatalf("ParseVODJSON: %v", err)
	}
	if info.Title != "Episode 1" || info.Duration != 1440 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
