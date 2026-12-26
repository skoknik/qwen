package teachertube

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.teachertube.com/video/pythagorean-theorem-339997")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.teachertube.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"title":"Pythagorean Theorem","duration":360,"mp4Url":"https://cdn.teachertube.com/339997.mp4"}`
	info, err := ParseMediaJSON(raw, "339997", "https://www.teachertube.com/video/pythagorean-theorem-339997")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Pythagorean Theorem" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "1", "https://www.teachertube.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
