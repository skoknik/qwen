package vidflex

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vidflex.tv/v/hockey-game-7")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vidflex.com/features")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Hockey Game 7","duration":7200,"hls_url":"https://cdn.vidflex.com/game7.m3u8"}`
	info, err := ParseVideoJSON(raw, "hockey-game-7", "https://vidflex.tv/v/hockey-game-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Hockey Game 7" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://vidflex.com"); err == nil {
		t.Fatal("expected error for missing hls_url")
	}
}
