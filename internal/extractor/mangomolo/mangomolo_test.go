package mangomolo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.mangomolo.com/v1/live?id=MzQ1Ng==")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://mangomolo.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"Dubai TV Live","is_live":true,"hls_url":"https://cdn.mangomolo.com/live.m3u8"}`
	info, err := ParseStreamJSON(raw, "MzQ1Ng==", "https://player.mangomolo.com/v1/live?id=MzQ1Ng==")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Dubai TV Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://player.mangomolo.com"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
