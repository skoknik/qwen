package thisoldhouse

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.thisoldhouse.com/watch/21083431/how-to-build-a-deck")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.thisoldhouse.com/magazine")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"How to Build a Deck","duration":1560,"hls":"https://cdn.thisoldhouse.com/21083431.m3u8"}`
	info, err := ParseVideoJSON(raw, "21083431", "https://www.thisoldhouse.com/watch/21083431/how-to-build-a-deck")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "How to Build a Deck" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.thisoldhouse.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
