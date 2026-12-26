package screenrec

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://screenrec.com/share/abc123XYZ")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://screenrec.com/download")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseShareJSON(t *testing.T) {
	raw := `{"title":"Bug Repro","duration":64,"mp4_url":"https://cdn.screenrec.com/abc123XYZ.mp4"}`
	info, err := ParseShareJSON(raw, "abc123XYZ", "https://screenrec.com/share/abc123XYZ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Bug Repro" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseShareJSON(`{}`, "x", "https://screenrec.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
