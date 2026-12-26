package telebruxelles

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://bx1.be/emissions/le-18h-journal-bruxellois")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://bx1.be/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Le 18h","duration":1800,"hls":"https://cdn.bx1.be/le18h.m3u8"}`
	info, err := ParseVideoJSON(raw, "le-18h-journal-bruxellois", "https://bx1.be/emissions/le-18h-journal-bruxellois")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Le 18h" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://bx1.be"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
