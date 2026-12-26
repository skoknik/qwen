package tvopengr

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvopen.gr/watch/194501/open-news")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.tvopen.gr/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"OPEN News","duration":2100,"hls":"https://cdn.tvopen.gr/194501.m3u8"}`
	info, err := ParseVideoJSON(raw, "194501", "https://www.tvopen.gr/watch/194501/open-news")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "OPEN News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.tvopen.gr"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
