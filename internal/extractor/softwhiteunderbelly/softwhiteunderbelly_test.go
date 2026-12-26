package softwhiteunderbelly

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.softwhiteunderbelly.com/videos/documentary-interview")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.softwhiteunderbelly.com/subscribe")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePage(t *testing.T) {
	page := `<meta property="og:title" content="Portrait Interview"><script>var src="https://cdn.example.invalid/interview.m3u8";</script>`
	info, err := ParsePage(page, "documentary-interview", "https://www.softwhiteunderbelly.com/videos/documentary-interview")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Portrait Interview" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePage(`<html></html>`, "x", "https://www.softwhiteunderbelly.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
