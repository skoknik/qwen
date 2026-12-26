package ctvnews

import (
	"net/url"
	"testing"
)

func TestCTVNewsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ctvnews.ca/video?clipId=2912345")
	if !e.Accept(u) {
		t.Fatal("expected CTV News URL to be accepted")
	}
	raw := []byte(`{"Id":2912345,"Name":"CTV National News","Duration":1320,"ManifestUrl":"https://capi.9c9media.com/2912345/manifest.m3u8"}`)
	info, err := ParseContentJSON(raw, "2912345", u.String())
	if err != nil {
		t.Fatalf("ParseContentJSON error: %v", err)
	}
	if info.Title != "CTV National News" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
