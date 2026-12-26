package stacommu

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.stacommu.jp/live/987654")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.stacommu.jp/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"title":"Stage Live","is_live":true,"hls_url":"https://cdn.stacommu.jp/987654.m3u8"}`
	info, err := ParseContentJSON(raw, "987654", "https://www.stacommu.jp/live/987654")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Stage Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://www.stacommu.jp"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
