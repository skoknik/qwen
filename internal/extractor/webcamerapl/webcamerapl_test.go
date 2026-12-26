package webcamerapl

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.webcamera.pl/kamera/krakow-rynek-glowny")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.webcamera.pl/kontakt")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Krakow Market Square"><script>hls="https://cdn.example.invalid/live/krakow.m3u8";</script>`
	info, err := ParsePage(page, "krakow-rynek-glowny", "https://www.webcamera.pl/kamera/krakow-rynek-glowny")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Krakow Market Square" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.webcamera.pl"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
