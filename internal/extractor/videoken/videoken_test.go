package videoken

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.videoken.com/embed/vk_9012")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://videoken.com/company")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"AI Lecture","duration":2400,"hls_url":"https://cdn.videoken.com/vk_9012.m3u8"}`
	info, err := ParseVideoJSON(raw, "vk_9012", "https://player.videoken.com/embed/vk_9012")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "AI Lecture" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://videoken.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
