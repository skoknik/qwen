package ridehome

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ridehome.info/podcast/techmeme-ride-home/thu-jan-01/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ridehome.info/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Techmeme Ride Home Ep 1"><audio src="https://cdn.example.invalid/ep1.mp3"></audio>`
	info, err := ParsePage(page, "thu-jan-01", "https://www.ridehome.info/podcast/techmeme-ride-home/thu-jan-01/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Techmeme Ride Home Ep 1" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.ridehome.info"); err == nil {
		t.Fatal("expected error for missing audio")
	}
}
