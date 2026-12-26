package ard

import (
	"net/url"
	"testing"
)

func TestARDParseItemJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ardmediathek.de/video/tagesschau/sendung/das-erste/Y3JpZDovL2Rhc2Vyc3Rl")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ardmediathek.de/video/...")
	}
	raw := []byte(`{"title":"Tagesschau","widgets":[{"synopsis":"Nachrichten","mediaCollection":{"embedded":{"_meta":{"durationSeconds":900},"streams":[{"kind":"main","media":[{"url":"https://cdn.ard.de/master.m3u8","maxVResolutionPx":1080,"mimeType":"application/vnd.apple.mpegurl"}]}]}}}]}`)
	info, err := ParseItemJSON(raw, "Y3JpZDovL2Rhc2Vyc3Rl", u.String())
	if err != nil {
		t.Fatalf("ParseItemJSON: %v", err)
	}
	if info.Title != "Tagesschau" || info.Duration != 900 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
