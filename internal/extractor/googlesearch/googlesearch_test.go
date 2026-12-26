package googlesearch

import (
	"net/url"
	"testing"
)

func TestAcceptAndParseQuery(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.google.com/search?tbm=vid&q=golang")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	q, n := ParseQuery("gvsearch5:yt-dlp go")
	if q != "yt-dlp go" || n != 5 {
		t.Fatalf("unexpected ParseQuery: %q %d", q, n)
	}
}

func TestParseSearchHTML(t *testing.T) {
	html := `<a href="/url?q=https%3A%2F%2Fexample.com%2Fv1.mp4&amp;sa=U">V1</a>`
	info, err := ParseSearchHTML(html, "golang", 5, "https://www.google.com/search?tbm=vid&q=golang")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].URL != "https://example.com/v1.mp4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSearchHTML(`<div>none</div>`, "golang", 5, "https://www.google.com"); err == nil {
		t.Fatal("expected error for empty results")
	}
}
