package tarangplus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tarangplus.in/shows/odia-drama-ep1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.tarangplus.in/help")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"title":"Odia Drama Ep 1","duration":1450,"hls_url":"https://cdn.tarangplus.in/ep1.m3u8"}`
	info, err := ParseContentJSON(raw, "odia-drama-ep1", "https://www.tarangplus.in/shows/odia-drama-ep1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Odia Drama Ep 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://www.tarangplus.in"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
