package microsoftembed

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://learn.microsoft.com/en-us/videoplayer/embed/RE4N7fG")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://learn.microsoft.com/en-us/docs/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEntryJSON(t *testing.T) {
	raw := `{"entry":{"title":"Azure Architecture","durationInSeconds":900,"highQualityVideoUrl":"https://cdn.learn.microsoft.com/video.mp4"}}`
	info, err := ParseEntryJSON(raw, "RE4N7fG", "https://learn.microsoft.com/en-us/videoplayer/embed/RE4N7fG")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Azure Architecture" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEntryJSON(`{}`, "x", "https://learn.microsoft.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
