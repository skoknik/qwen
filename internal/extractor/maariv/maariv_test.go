package maariv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.maariv.co.il/news/politics/Article-1089451")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.maariv.co.il/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"News Report","duration":145,"hls":"https://cdn.maariv.co.il/1089451.m3u8"}`
	info, err := ParseVideoJSON(raw, "1089451", "https://www.maariv.co.il/news/politics/Article-1089451")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "News Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.maariv.co.il"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
