package sproutvideo

import (
	"net/url"
	"testing"
)

func TestSproutVideoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videos.sproutvideo.com/embed/a1b2c3d4e5f6a7b8/token123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для SproutVideo")
	}
	payload := []byte(`{"id":"a1b2c3d4e5f6a7b8","title":"Product Demo","duration":340,"poster_frame_url":"https://sproutvideo.com/p.jpg","hls_url":"https://hls.sproutvideo.com/a1b2.m3u8"}`)
	info, err := ParseEmbedJSON(payload, "a1b2c3d4e5f6a7b8", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Product Demo" || info.Duration != 340 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
