package skylinewebcams

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.skylinewebcams.com/en/webcam/italia/veneto/venezia/piazza-san-marco.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.skylinewebcams.com/en/top-live-cams.html")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseCamJSON(t *testing.T) {
	raw := `{"title":"Piazza San Marco","source":"https://hd-auth.skylinewebcams.com/live.m3u8"}`
	info, err := ParseCamJSON(raw, "piazza-san-marco", "https://www.skylinewebcams.com/en/webcam/italia/veneto/venezia/piazza-san-marco.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Piazza San Marco" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseCamJSON(`{}`, "x", "https://www.skylinewebcams.com"); err == nil {
		t.Fatal("expected error for missing source")
	}
}
