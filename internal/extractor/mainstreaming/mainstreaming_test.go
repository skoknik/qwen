package mainstreaming

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://webtools.msvdn.net/embed/ms_5544")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://mainstreaming.tv/company")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEmbedJSON(t *testing.T) {
	raw := `{"title":"Edge Live","is_live":true,"hls_url":"https://cdn.msvdn.net/ms_5544.m3u8"}`
	info, err := ParseEmbedJSON(raw, "ms_5544", "https://webtools.msvdn.net/embed/ms_5544")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Edge Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEmbedJSON(`{}`, "x", "https://mainstreaming.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
