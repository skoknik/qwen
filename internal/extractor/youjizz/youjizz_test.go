package youjizz

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.youjizz.com/videos/sample-clip-2189178.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.youjizz.com/tags")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEncodingsJSON(t *testing.T) {
	raw := `[{"quality":"720","filename":"//cdn.example.invalid/720.mp4"},{"quality":"480","filename":"//cdn.example.invalid/480.mp4"}]`
	info, err := ParseEncodingsJSON(raw, "2189178", "https://www.youjizz.com/videos/sample-clip-2189178.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 2 || info.Formats[0].URL != "https://cdn.example.invalid/720.mp4" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEncodingsJSON(`[]`, "x", "https://www.youjizz.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
