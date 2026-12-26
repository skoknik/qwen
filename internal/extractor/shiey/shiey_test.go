package shiey

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.shiey.com/videos/v/journey-across-europe")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.shiey.com/music")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Journey Across Europe"><source src="https://cdn.example.invalid/journey/master.m3u8">`
	info, err := ParsePage(page, "journey-across-europe", "https://www.shiey.com/videos/v/journey-across-europe")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Journey Across Europe" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.shiey.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
