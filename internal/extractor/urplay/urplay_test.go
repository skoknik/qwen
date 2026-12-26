package urplay

import (
	"net/url"
	"testing"
)

func TestURPlayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://urplay.se/program/234567-vetenskapens-varld")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"234567","title":"Vetenskapens varld","duration":1680,"image":"https://assets.ur.se/i.jpg","streamingInfo":{"hd":{"location":"https://stream.ur.se/234567_hd.m3u8"}}}`)
	info, err := ParseProductJSON(raw, "234567", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Vetenskapens varld" || info.Duration != 1680 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
