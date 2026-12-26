package freespeech

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://freespeech.org/stories/climate-summit-report")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://freespeech.org/donate")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStoryJSON(t *testing.T) {
	raw := `{"id":"fs12","title":"Climate Summit Report","duration":1420,"hls":"https://cdn.freespeech.org/fs12.m3u8"}`
	info, err := ParseStoryJSON(raw, "climate-summit-report", "https://freespeech.org/stories/climate-summit-report")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "fs12" || info.Title != "Climate Summit Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStoryJSON(`{}`, "x", "https://freespeech.org"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
