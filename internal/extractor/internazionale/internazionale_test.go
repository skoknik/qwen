package internazionale

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.internazionale.it/video/2026/03/15/reportage-mediterraneo")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.internazionale.it/notizie")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"id":"int-901","title":"Reportage Mediterraneo","duration":420,"hls":"https://cdn.internazionale.it/901.m3u8"}`
	info, err := ParseVideoJSON(raw, "reportage-mediterraneo", "https://www.internazionale.it/video/2026/03/15/reportage-mediterraneo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "int-901" || len(info.Formats) != 1 || info.Duration != 420 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.internazionale.it"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
