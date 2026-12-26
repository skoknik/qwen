package yfanefa

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.yfanefa.com/record/21045")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.yfanefa.com/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseRecordJSON(t *testing.T) {
	raw := `{"title":"Yorkshire 1954","duration":420,"video_url":"https://cdn.yfanefa.com/21045.mp4"}`
	info, err := ParseRecordJSON(raw, "21045", "https://www.yfanefa.com/record/21045")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Yorkshire 1954" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseRecordJSON(`{}`, "x", "https://www.yfanefa.com"); err == nil {
		t.Fatal("expected error for missing video")
	}
}
