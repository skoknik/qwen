package redbee

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://exposure.api.redbee.live/asset/asset_12345")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://redbeemedia.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePlayJSON(t *testing.T) {
	raw := `{"title":"Exposure Live","formats":[{"format":"HLS","mediaLocator":"https://cdn.redbee.live/master.m3u8","live":true}]}`
	info, err := ParsePlayJSON(raw, "asset_12345", "https://exposure.api.redbee.live/asset/asset_12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Exposure Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePlayJSON(`{}`, "x", "https://redbeemedia.com"); err == nil {
		t.Fatal("expected error for missing formats")
	}
}
