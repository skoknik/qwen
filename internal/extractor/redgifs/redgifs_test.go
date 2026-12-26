package redgifs

import (
	"net/url"
	"testing"
)

func TestRedGifsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.redgifs.com/watch/brightgoldenfalcon")
	if !e.Accept(u) {
		t.Fatal("expected redgifs watch URL to be accepted")
	}
	raw := []byte(`{"gif":{"id":"brightgoldenfalcon","userName":"creator1","duration":14.2,"width":1080,"height":1920,"hasAudio":true,"urls":{"sd":"https://media.redgifs.com/sd.mp4","hd":"https://media.redgifs.com/hd.mp4","poster":"https://media.redgifs.com/poster.jpg"}}}`)
	info, err := ParseGifJSON(raw, "brightgoldenfalcon", u.String())
	if err != nil {
		t.Fatalf("ParseGifJSON error: %v", err)
	}
	if info.Uploader != "creator1" || len(info.Formats) != 2 || info.AgeLimit != 18 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
