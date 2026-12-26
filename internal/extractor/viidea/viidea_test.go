package viidea

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videolectures.net/icml2024_keynote/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://videolectures.net/search/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLectureJSON(t *testing.T) {
	raw := `{"title":"ICML Keynote","author":"Prof Smith","duration":3600,"mp4_url":"https://cdn.viidea.net/icml.mp4"}`
	info, err := ParseLectureJSON(raw, "icml2024_keynote", "https://videolectures.net/icml2024_keynote/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "ICML Keynote" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLectureJSON(`{}`, "x", "https://viidea.net"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
