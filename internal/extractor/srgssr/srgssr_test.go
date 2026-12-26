package srgssr

import (
	"net/url"
	"testing"
)

func TestSRGSSRParseMediaComposition(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.srf.ch/play/tv/tagesschau/video/hauptausgabe?urn=urn:srf:video:abc12345-6789")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL srf.ch/play/tv/...?urn=...")
	}
	raw := []byte(`{"chapterList":[{"id":"abc12345-6789","title":"Tagesschau","duration":1500000,"resourceList":[{"url":"https://srf-vod.akamaized.net/abc12345/master.m3u8","protocol":"HLS","quality":"HD"}]}]}`)
	info, err := ParseMediaComposition(raw, "urn:srf:video:abc12345-6789", u.String())
	if err != nil {
		t.Fatalf("ParseMediaComposition: %v", err)
	}
	if info.Title != "Tagesschau" || info.Duration != 1500 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
