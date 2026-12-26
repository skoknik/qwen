package restudy

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.restudy.dk/video/fysik-energi/id/1637")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.restudy.dk/fag")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLessonJSON(t *testing.T) {
	raw := `{"title":"Fysik og Energi","duration":540,"mp4":"https://cdn.restudy.dk/1637.mp4"}`
	info, err := ParseLessonJSON(raw, "1637", "https://www.restudy.dk/video/fysik-energi/id/1637")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Fysik og Energi" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLessonJSON(`{}`, "x", "https://www.restudy.dk"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
