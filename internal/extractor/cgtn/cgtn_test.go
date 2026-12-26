package cgtn

import (
	"net/url"
	"testing"
)

func TestCGTNAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://news.cgtn.com/news/2024-06-01/1796812345678901248/index.html")
	if !e.Accept(u) {
		t.Fatal("expected CGTN URL to be accepted")
	}
	html := []byte(`<html><head><meta property="og:title" content="CGTN World Report"><meta property="og:image" content="https://news.cgtn.com/thumb.jpg"></head><body><div data-video="https://video.cgtn.com/news/master.m3u8"></div></body></html>`)
	info, err := ParseHTML(html, "1796812345678901248", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Title != "CGTN World Report" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
