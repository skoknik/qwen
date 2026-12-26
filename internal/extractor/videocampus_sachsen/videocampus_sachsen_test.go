package videocampus_sachsen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videocampus.sachsen.de/video/Vorlesung-Informatik/a1b2c3d4e5f6")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://videocampus.sachsen.de/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Vorlesung Informatik","duration":5400,"hlsUrl":"https://videocampus.sachsen.de/a1b2c3d4e5f6.m3u8"}`
	info, err := ParseVideoJSON(raw, "a1b2c3d4e5f6", "https://videocampus.sachsen.de/video/Vorlesung-Informatik/a1b2c3d4e5f6")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Vorlesung Informatik" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://videocampus.sachsen.de"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
