package viously

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.viously.com/export/aBcDeFg123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.viously.com/solutions")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"video":{"title":"News Clip","duration":95,"hls":"https://cdn.viously.com/aBcDeFg123.m3u8"}}`
	info, err := ParseVideoJSON(raw, "aBcDeFg123", "https://www.viously.com/export/aBcDeFg123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "News Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.viously.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
