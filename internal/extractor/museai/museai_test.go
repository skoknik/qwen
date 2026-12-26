package museai

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://muse.ai/v/AbCdEf123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://muse.ai/pricing")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Product Demo","duration":185,"hls_url":"https://cdn.muse.ai/AbCdEf123/master.m3u8"}`
	info, err := ParseVideoJSON(raw, "AbCdEf123", "https://muse.ai/v/AbCdEf123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Product Demo" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://muse.ai"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
