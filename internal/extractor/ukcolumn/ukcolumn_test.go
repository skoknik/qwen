package ukcolumn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ukcolumn.org/video/uk-column-news-sample")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ukcolumn.org/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"UK Column News","duration":3600,"stream_url":"https://cdn.ukcolumn.org/news.m3u8"}`
	info, err := ParseVideoJSON(raw, "uk-column-news-sample", "https://www.ukcolumn.org/video/uk-column-news-sample")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "UK Column News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.ukcolumn.org"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
