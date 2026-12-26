package vidio

import (
	"net/url"
	"testing"
)

func TestVidioAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.vidio.com/watch/7654321-highlight-match")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Vidio")
	}
	payload := []byte(`{"id":7654321,"title":"Highlight Match","duration":485,"image_url":"https://vidio.com/i.jpg","channel_name":"Vidio Sports","stream_url":"https://cdn.vidio.com/7654321.m3u8"}`)
	info, err := ParseStreamJSON(payload, "7654321", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Highlight Match" || info.Duration != 485 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
