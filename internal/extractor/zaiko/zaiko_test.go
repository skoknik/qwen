package zaiko

import (
	"net/url"
	"testing"
)

func TestZaikoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://zaiko.io/event/352001/stream/98123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Zaiko")
	}
	payload := []byte(`{"event_id":"352001","title":"Tokyo Live Concert","duration":7200,"poster":"https://zaiko.io/p.jpg","artist_name":"Neon Band","hls_url":"https://stream.zaiko.io/352001.m3u8"}`)
	info, err := ParseStreamMetaJSON(payload, "98123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Tokyo Live Concert" || info.Duration != 7200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
