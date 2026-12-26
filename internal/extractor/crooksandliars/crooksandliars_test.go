package crooksandliars

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://embed.crooksandliars.com/embed/8RUoPA3D")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://crooksandliars.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseManifestJSON(t *testing.T) {
	raw := `{"title":"Press Briefing","duration":185,"author":"C&L","flavors":[{"id":"mp4-high","mime":"video/mp4","url":"https://cdn.crooksandliars.com/8RUoPA3D.mp4"}]}`
	info, err := ParseManifestJSON(raw, "8RUoPA3D", "https://embed.crooksandliars.com/embed/8RUoPA3D")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Press Briefing" || len(info.Formats) != 1 || info.Uploader != "C&L" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseManifestJSON(`{}`, "x", "https://crooksandliars.com"); err == nil {
		t.Fatal("expected error for empty flavors")
	}
}
