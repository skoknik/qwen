package tvnoe

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvnoe.cz/porad/41205-dokument-dne")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.tvnoe.cz/program")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Dokument dne","duration":2640,"hls":"https://cdn.tvnoe.cz/41205.m3u8"}`
	info, err := ParseVideoJSON(raw, "41205", "https://www.tvnoe.cz/porad/41205")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Dokument dne" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.tvnoe.cz"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
