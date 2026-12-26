package pr0gramm

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://pr0gramm.com/top/5466437")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://pr0gramm.com/rules")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseItemsJSON(t *testing.T) {
	raw := `{"items":[{"id":5466437,"image":"2026/01/01/clip.mp4","thumb":"2026/01/01/clip.jpg","user":"tester","width":1280,"height":720,"audio":true}]}`
	info, err := ParseItemsJSON(raw, "5466437", "https://pr0gramm.com/top/5466437")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "tester" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseItemsJSON(`{"items":[]}`, "x", "https://pr0gramm.com"); err == nil {
		t.Fatal("expected error for empty items")
	}
}
