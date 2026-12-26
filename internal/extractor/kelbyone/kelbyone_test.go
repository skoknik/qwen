package kelbyone

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://members.kelbyone.com/course/studio-lighting-basics")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://members.kelbyone.com/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseCourseJSON(t *testing.T) {
	raw := `{"title":"Studio Lighting Basics","instructor":"Scott Kelby","duration":940,"hlsUrl":"https://cdn.kelbyone.com/lighting.m3u8"}`
	info, err := ParseCourseJSON(raw, "studio-lighting-basics", "https://members.kelbyone.com/course/studio-lighting-basics")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Scott Kelby" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseCourseJSON(`{}`, "x", "https://members.kelbyone.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
