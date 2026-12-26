package amazon

import (
	"net/url"
	"testing"
)

func TestAmazonAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.amazon.com/vdp/0a1b2c3d4e5f")
	if !e.Accept(u) {
		t.Fatal("expected Amazon VDP URL to be accepted")
	}
	raw := []byte(`{"id":"0a1b2c3d4e5f","title":"Product Demo","duration":95,"hlsUrl":"https://m.media-amazon.com/video/0a1b2c3d4e5f.m3u8","mp4Url":"https://m.media-amazon.com/video/0a1b2c3d4e5f.mp4"}`)
	info, err := ParseVideoJSON(raw, "0a1b2c3d4e5f", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Product Demo" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
