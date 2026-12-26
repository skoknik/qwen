package vidyard

import (
	"net/url"
	"testing"
)

func TestVidyardParsePlayerJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://share.vidyard.com/watch/AbCdEfGhIjKlMnOpQrStUv")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL share.vidyard.com/watch/<uuid>")
	}
	raw := []byte(`{"payload":{"name":"Product Demo","chapters":[{"length_in_seconds":315,"sources":{"hls":[{"url":"https://cdn.vidyard.com/hls/master.m3u8","profile":"auto"}],"mp4":[{"url":"https://cdn.vidyard.com/mp4/1080p.mp4","profile":"1080p"}]}}]}}`)
	info, err := ParsePlayerJSON(raw, "AbCdEfGhIjKlMnOpQrStUv", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerJSON: %v", err)
	}
	if info.Title != "Product Demo" || info.Duration != 315 || len(info.Formats) != 2 || info.Formats[1].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
