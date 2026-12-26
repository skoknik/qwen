package nate

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.nate.com/clip/4512389")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://tv.nate.com/ranking")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Drama Highlight","duration":195,"hls":"https://cdn.tv.nate.com/4512389.m3u8"}`
	info, err := ParseVideoJSON(raw, "4512389", "https://tv.nate.com/clip/4512389")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Drama Highlight" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://tv.nate.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
