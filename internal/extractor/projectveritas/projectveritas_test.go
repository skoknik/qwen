package projectveritas

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.projectveritas.com/news/sample-report")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.projectveritas.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Field Report"><script>var src="https://stream.mux.com/abc123XYZ.m3u8";</script>`
	info, err := ParsePage(page, "sample-report", "https://www.projectveritas.com/news/sample-report")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Field Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.projectveritas.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
