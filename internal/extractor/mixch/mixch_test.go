package mixch

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://mixch.tv/u/17482910/live")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://mixch.tv/ranking")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Evening Acoustic Live","userName":"Hana","isLive":true,"hls":"https://live.mixch.tv/17482910.m3u8"}`
	info, err := ParseVideoJSON(raw, "17482910", "https://mixch.tv/u/17482910/live")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsLive || info.Uploader != "Hana" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://mixch.tv"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
