package zattoo

import (
	"net/url"
	"testing"
)

func TestZattooAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://zattoo.com/live/srf1")
	if !e.Accept(u) {
		t.Fatal("expected zattoo live URL to be accepted")
	}
	raw := []byte(`{"success":true,"stream":{"watch_urls":[{"url":"https://fr5-hls.zahs.tv/srf1/index.m3u8","maxrate":5000}]}}`)
	info, err := ParseWatchJSON(raw, "srf1", u.String())
	if err != nil {
		t.Fatalf("ParseWatchJSON error: %v", err)
	}
	if !info.IsLive || len(info.Formats) != 1 || info.Formats[0].TBR != 5000 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
