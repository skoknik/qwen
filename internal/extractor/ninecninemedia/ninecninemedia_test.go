package ninecninemedia

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://capi.9c9media.com/destinations/ctv_web/platforms/desktop/contents/1234567")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://capi.9c9media.com/health")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"Name":"CTV Special","Desc":"Full episode","Duration":2640,"hls":"https://cdn.9c9media.com/1234567.m3u8"}`
	info, err := ParseContentJSON(raw, "1234567", "https://capi.9c9media.com/destinations/ctv_web/platforms/desktop/contents/1234567")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "CTV Special" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://capi.9c9media.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
