package frontro

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://frontrow.co.in/course/music-production/lesson-1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://frontrow.co.in/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLessonJSON(t *testing.T) {
	raw := `{"title":"Beat Making 101","duration":840,"hls_url":"https://cdn.frontrow.co.in/lesson1.m3u8"}`
	info, err := ParseLessonJSON(raw, "lesson-1", "https://frontrow.co.in/course/music-production/lesson-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Beat Making 101" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLessonJSON(`{}`, "x", "https://frontrow.co.in"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
