package altcensored

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://altcensored.com/watch?v=k9LmN0pQrSt")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://altcensored.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseHTML(t *testing.T) {
	html := `<meta property="og:title" content="Archived Clip"><meta property="og:image" content="https://cdn.altcensored.com/thumb.jpg"><video><source src="https://cdn.altcensored.com/k9LmN0pQrSt.mp4" type="video/mp4"></video>`
	info, err := ParseHTML(html, "k9LmN0pQrSt", "https://altcensored.com/watch?v=k9LmN0pQrSt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Archived Clip" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseHTML(`<html></html>`, "x", "https://altcensored.com"); err == nil {
		t.Fatal("expected error for missing sources")
	}
}
