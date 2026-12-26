package pornflip

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pornflip.com/v/abc123XYZ")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.pornflip.com/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Sample Flip Clip"><script>src="https://cdn.example.invalid/abc123XYZ.m3u8";</script>`
	info, err := ParsePage(page, "abc123XYZ", "https://www.pornflip.com/v/abc123XYZ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Flip Clip" || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.pornflip.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
