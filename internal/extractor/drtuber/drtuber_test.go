package drtuber

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.drtuber.com/video/1740434/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.drtuber.com/tags")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigJSON(t *testing.T) {
	raw := `{"title":"Sample Clip","duration":180,"files":{"hq":"https://cdn.example.invalid/hq.mp4","lq":"https://cdn.example.invalid/lq.mp4"}}`
	info, err := ParseConfigJSON(raw, "1740434", "https://www.drtuber.com/video/1740434/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Clip" || info.AgeLimit != 18 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigJSON(`{}`, "x", "https://www.drtuber.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
