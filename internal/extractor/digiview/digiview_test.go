package digiview

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.digiview.ro/video/dv_1020")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.digiview.ro/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Bucharest Live","duration":480,"hls_url":"https://cdn.digiview.ro/dv_1020.m3u8"}`
	info, err := ParseVideoJSON(raw, "dv_1020", "https://www.digiview.ro/video/dv_1020")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Bucharest Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.digiview.ro"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
