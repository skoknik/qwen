package bild

import (
	"net/url"
	"testing"
)

func TestBildAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bild.de/video/clip/news/aktueller-bericht-87654321.bild.html")
	if !e.Accept(u) {
		t.Fatal("expected BILD URL to be accepted")
	}
	raw := []byte(`{"title":"Aktueller Bericht","durationSec":145,"clipList":[{"srces":[{"src":"https://cdn.bild.de/87654321.mp4","type":"video/mp4"}]}]}`)
	info, err := ParseVideoJSON(raw, "87654321", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Aktueller Bericht" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
