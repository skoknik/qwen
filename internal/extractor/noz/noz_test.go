package noz

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.noz.de/video/25151/regionale-nachrichten")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.noz.de/lokales")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Regionale Nachrichten","duration":98,"mp4":"https://cdn.noz.de/25151.mp4"}`
	info, err := ParseVideoJSON(raw, "25151", "https://www.noz.de/video/25151/regionale-nachrichten")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Regionale Nachrichten" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.noz.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
