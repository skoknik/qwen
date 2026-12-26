package raywenderlich

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.kodeco.com/3456-swiftui-fundamentals/lessons/1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.kodeco.com/library")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLessonJSON(t *testing.T) {
	raw := `{"title":"Introduction to SwiftUI","duration":480,"hls":"https://cdn.kodeco.com/l1.m3u8"}`
	info, err := ParseLessonJSON(raw, "1", "https://www.kodeco.com/3456-swiftui-fundamentals/lessons/1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Introduction to SwiftUI" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLessonJSON(`{}`, "1", "https://www.kodeco.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
