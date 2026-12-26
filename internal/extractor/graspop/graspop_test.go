package graspop

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vod.graspop.be/en/100642/main-stage-concert")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vod.graspop.be/en/lineup")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Main Stage Set","artist":"Iron Band","duration":3900,"hls":"https://cdn.graspop.be/100642.m3u8"}`
	info, err := ParseVideoJSON(raw, "100642", "https://vod.graspop.be/en/100642/main-stage-concert")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Iron Band" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://vod.graspop.be"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
