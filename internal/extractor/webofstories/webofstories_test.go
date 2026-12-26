package webofstories

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.webofstories.com/play/donald.knuth/1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.webofstories.com/people")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStoryJSON(t *testing.T) {
	raw := `{"title":"Early Days in Milwaukee","speaker":"Donald Knuth","duration":285,"mp4Url":"https://cdn.webofstories.com/knuth_1.mp4"}`
	info, err := ParseStoryJSON(raw, "1", "https://www.webofstories.com/play/donald.knuth/1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Donald Knuth" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStoryJSON(`{}`, "1", "https://www.webofstories.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
