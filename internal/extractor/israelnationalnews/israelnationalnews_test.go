package israelnationalnews

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.israelnationalnews.com/news/388120")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.israelnationalnews.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Evening Briefing","duration":610,"videoUrl":"https://cdn.inn.co.il/388120.mp4","audioUrl":"https://cdn.inn.co.il/388120.mp3"}`
	info, err := ParseVideoJSON(raw, "388120", "https://www.israelnationalnews.com/news/388120")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Briefing" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://inn.co.il"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
