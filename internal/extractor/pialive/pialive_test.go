package pialive

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://pia-live-stream.jp/perf/241005-01")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://pia-live-stream.jp/faq")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePerfJSON(t *testing.T) {
	raw := `{"title":"Budokan Live","duration":7200,"stream_url":"https://cdn.pia-live-stream.jp/241005.m3u8"}`
	info, err := ParsePerfJSON(raw, "241005-01", "https://pia-live-stream.jp/perf/241005-01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Budokan Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePerfJSON(`{}`, "x", "https://pia-live-stream.jp"); err == nil {
		t.Fatal("expected error for missing stream_url")
	}
}
