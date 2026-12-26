package performgroup

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.performgroup.com/eplayer/1a2b3c4d5e")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://performgroup.com/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVODJSON(t *testing.T) {
	raw := `{"title":"Match Highlights","duration":195,"hls_url":"https://cdn.performgroup.com/1a2b3c4d5e.m3u8"}`
	info, err := ParseVODJSON(raw, "1a2b3c4d5e", "https://player.performgroup.com/eplayer/1a2b3c4d5e")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Match Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVODJSON(`{}`, "x", "https://player.performgroup.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
