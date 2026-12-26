package bet

import (
	"net/url"
	"testing"
)

func TestBETAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bet.com/video-clips/xyz98765/awards-highlight")
	if !e.Accept(u) {
		t.Fatal("expected bet URL to be accepted")
	}
	raw := []byte(`{"id":"xyz98765","title":"BET Awards Highlight","duration":245,"hlsUrl":"https://vod.bet.com/xyz98765/index.m3u8"}`)
	info, err := ParseVideoJSON(raw, "xyz98765", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "BET Awards Highlight" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
