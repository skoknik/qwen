package unitednations

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://webtv.un.org/en/asset/k1p/k1p9abc123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://webtv.un.org/en/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Security Council Session","description":"Live debate","duration":5400,"hls":"https://cdn.webtv.un.org/k1p9abc123.m3u8","mp4":"https://cdn.webtv.un.org/k1p9abc123.mp4"}`
	info, err := ParseVideoJSON(raw, "k1p9abc123", "https://webtv.un.org/en/asset/k1p/k1p9abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Security Council Session" || len(info.Formats) != 2 || info.Duration != 5400 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://webtv.un.org"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
