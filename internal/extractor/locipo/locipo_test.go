package locipo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://locipo.jp/creative/9a7b5c3d-1111-4222-8333-444455556666")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://locipo.jp/live")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Nagoya Evening Show","duration":1800,"hlsUrl":"https://cdn.locipo.jp/9a7b5c3d.m3u8"}`
	info, err := ParseVideoJSON(raw, "9a7b5c3d", "https://locipo.jp/creative/9a7b5c3d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nagoya Evening Show" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://locipo.jp"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
