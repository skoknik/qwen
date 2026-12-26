package laxarxames

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.laxarxames.cat/movie-details/3495761")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.laxarxames.cat/directe")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseAssetJSON(t *testing.T) {
	raw := `{"title":"Castells en Directe","duration":3600,"hls":"https://cdn.laxarxames.cat/3495761.m3u8"}`
	info, err := ParseAssetJSON(raw, "3495761", "https://www.laxarxames.cat/movie-details/3495761")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Castells en Directe" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseAssetJSON(`{}`, "x", "https://www.laxarxames.cat"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
