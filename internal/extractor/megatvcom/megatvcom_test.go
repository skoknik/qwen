package megatvcom

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.megatv.com/etvshows/123456/mega-gegonota")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.megatv.com/program")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"MEGA Gegonota","duration":2400,"hls":"https://cdn.megatv.com/123456.m3u8"}`
	info, err := ParseVideoJSON(raw, "mega-gegonota", "https://www.megatv.com/etvshows/123456/mega-gegonota")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "MEGA Gegonota" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.megatv.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
