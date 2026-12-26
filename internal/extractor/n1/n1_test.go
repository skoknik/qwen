package n1

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://n1info.rs/video/dnevnik-u-19-sati")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://n1info.rs/program/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Dnevnik u 19","duration":1800,"hls":"https://cdn.n1info.rs/dnevnik.m3u8"}`
	info, err := ParseVideoJSON(raw, "dnevnik-u-19-sati", "https://n1info.rs/video/dnevnik-u-19-sati")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Dnevnik u 19" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://n1info.rs"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
