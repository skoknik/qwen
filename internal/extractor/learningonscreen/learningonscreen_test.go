package learningonscreen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://learningonscreen.ac.uk/ondemand/index.php/prog/005AB123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://learningonscreen.ac.uk/about/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseProgJSON(t *testing.T) {
	raw := `{"title":"Archive Lecture","channel":"BBC Four","duration":3600,"hls":"https://cdn.learningonscreen.ac.uk/005AB123.m3u8"}`
	info, err := ParseProgJSON(raw, "005AB123", "https://learningonscreen.ac.uk/ondemand/index.php/prog/005AB123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "BBC Four" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseProgJSON(`{}`, "x", "https://learningonscreen.ac.uk"); err == nil {
		t.Fatal("expected error for missing hls")
	}
}
