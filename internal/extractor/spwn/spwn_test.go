package spwn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://virtual.spwn.jp/events/24031601-concert")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://spwn.jp/faq")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEventJSON(t *testing.T) {
	raw := `{"title":"Virtual Fes 2026","duration":9000,"hls_url":"https://cdn.spwn.jp/24031601.m3u8"}`
	info, err := ParseEventJSON(raw, "24031601-concert", "https://virtual.spwn.jp/events/24031601-concert")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Virtual Fes 2026" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEventJSON(`{}`, "x", "https://spwn.jp"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
