package tvw

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvw.org/watch/?eventID=2025011042")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.tvw.org/about/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEventJSON(t *testing.T) {
	raw := `{"title":"State Senate Floor Session","duration":4200,"hls":"https://cdn.tvw.org/2025011042.m3u8"}`
	info, err := ParseEventJSON(raw, "2025011042", "https://www.tvw.org/watch/?eventID=2025011042")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "State Senate Floor Session" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEventJSON(`{}`, "x", "https://www.tvw.org"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
