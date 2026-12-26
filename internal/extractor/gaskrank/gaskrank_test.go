package gaskrank

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gaskrank.tv/tv/motorrad-fun/trackday-lap-2025.htm")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.gaskrank.tv/tv/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseHTML(t *testing.T) {
	html := `<meta property="og:title" content="Trackday Lap 2025"><video src="https://cdn.gaskrank.tv/lap2025.mp4"></video>`
	info, err := ParseHTML(html, "trackday-lap-2025", "https://www.gaskrank.tv/tv/motorrad-fun/trackday-lap-2025.htm")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Trackday Lap 2025" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseHTML(`<html></html>`, "x", "https://www.gaskrank.tv"); err == nil {
		t.Fatal("expected error for missing mp4")
	}
}
