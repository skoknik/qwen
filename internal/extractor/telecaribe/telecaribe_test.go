package telecaribe

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.telecaribe.co/capitulo/carnaval-barranquilla-2026")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://play.telecaribe.co/acerca")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Carnaval de Barranquilla","duration":3600,"hls":"https://cdn.telecaribe.co/carnaval.m3u8"}`
	info, err := ParseVideoJSON(raw, "carnaval-barranquilla-2026", "https://play.telecaribe.co/capitulo/carnaval-barranquilla-2026")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Carnaval de Barranquilla" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://play.telecaribe.co"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
