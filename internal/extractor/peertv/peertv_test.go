package peertv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.peer.tv/videos/south-tyrol-alps")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.peer.tv/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Alps Panorama"><script>var src="https://cdn.example.invalid/alps.m3u8";</script>`
	info, err := ParsePage(page, "south-tyrol-alps", "https://www.peer.tv/videos/south-tyrol-alps")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Alps Panorama" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.peer.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
