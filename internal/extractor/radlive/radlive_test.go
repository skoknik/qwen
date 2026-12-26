package radlive

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://radlive.jp/channels/main/videos/89012")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://radlive.jp/terms")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Acoustic Night","duration":3400,"hls_url":"https://cdn.radlive.jp/89012.m3u8"}`
	info, err := ParseVideoJSON(raw, "89012", "https://radlive.jp/channels/main/videos/89012")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Acoustic Night" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://radlive.jp"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
