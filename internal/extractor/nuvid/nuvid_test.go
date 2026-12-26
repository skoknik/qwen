package nuvid

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nuvid.com/video/1310741/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.nuvid.com/categories")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseConfigJSON(t *testing.T) {
	raw := `{"title":"Sample Nuvid Clip","duration":240,"files":{"hq":"https://cdn.example.invalid/hq.mp4"}}`
	info, err := ParseConfigJSON(raw, "1310741", "https://www.nuvid.com/video/1310741/sample-clip")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample Nuvid Clip" || info.Duration != 240 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseConfigJSON(`{}`, "x", "https://www.nuvid.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
