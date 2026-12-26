package zapiks

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.zapiks.fr/alps-freeride-session.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.zapiks.fr/pro/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Alps Freeride"><source src="https://cdn.example.invalid/freeride.mp4">`
	info, err := ParsePage(page, "alps-freeride-session", "https://www.zapiks.fr/alps-freeride-session.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Alps Freeride" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.zapiks.fr"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
