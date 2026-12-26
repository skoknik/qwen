package lnk

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://lnk.lt/video/zinios/246810")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://lnk.lt/tiesiogiai")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigJSON(t *testing.T) {
	raw := `{"videoInfo":{"title":"LNK Žinios","duration":2100,"videoUrl":"https://cdn.lnk.lt/246810.m3u8"}}`
	info, err := ParseConfigJSON(raw, "246810", "https://lnk.lt/video/zinios/246810")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "LNK Žinios" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigJSON(`{}`, "x", "https://lnk.lt"); err == nil {
		t.Fatal("expected error for missing videoUrl")
	}
}
