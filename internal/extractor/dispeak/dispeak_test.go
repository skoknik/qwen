package dispeak

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://events.dispeak.com/video/conf2025_talk1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://dispeak.com/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSessionJSON(t *testing.T) {
	raw := `{"title":"Keynote Speech","speaker":"Dr. Jane","duration":2700,"mp4_url":"https://cdn.dispeak.com/talk1.mp4"}`
	info, err := ParseSessionJSON(raw, "conf2025_talk1", "https://events.dispeak.com/video/conf2025_talk1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Keynote Speech" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSessionJSON(`{}`, "x", "https://dispeak.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
