package crowdbunker

import (
	"net/url"
	"testing"
)

func TestCrowdBunkerAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://crowdbunker.com/v/0wA1b2C3d4")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Independent Debate","description":"Panel discussion","duration":2100,"thumbnailUrl":"https://cdn.crowdbunker.com/p.jpg","channel":{"name":"Forum"},"hlsUrl":"https://cdn.crowdbunker.com/0wA1b2C3d4.m3u8"}`
	info, err := ParseVideoJSON(raw, "0wA1b2C3d4", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Independent Debate" || info.Uploader != "Forum" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
