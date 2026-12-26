package elementorembed

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://elementor.com/page?elementor_video=hero")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://elementor.com/blog")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSettingsJSON(t *testing.T) {
	raw := `{"title":"Hero Video","hosted_url":{"url":"https://cdn.example.com/hero.mp4"}}`
	info, err := ParseSettingsJSON(raw, "hero", "https://elementor.com/page?elementor_video=hero")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Hero Video" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSettingsJSON(`{}`, "x", "https://elementor.com"); err == nil {
		t.Fatal("expected error for missing video url")
	}
}
