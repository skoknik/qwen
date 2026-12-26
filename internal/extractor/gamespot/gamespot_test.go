package gamespot

import (
	"net/url"
	"testing"
)

func TestGameSpotParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.gamespot.com/videos/starfield-review/2300-6462123/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL gamespot.com/videos/<slug>/2300-<id>/")
	}
	htmlDoc := `<html><div data-video='{&quot;title&quot;:&quot;Starfield Review&quot;,&quot;lengthSeconds&quot;:615,&quot;videoStreams&quot;:{&quot;adaptive_stream&quot;:&quot;https://cdn.gamespot.com/6462123/master.m3u8&quot;}}'></div></html>`
	info, err := ParseWebpage(htmlDoc, "2300-6462123", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Starfield Review" || info.Duration != 615 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
