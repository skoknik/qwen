package uliza

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player-api.p.uliza.jp/v1/players/default-player")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://uliza.jp/company")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePlayerJSON(t *testing.T) {
	raw := `{"title":"ULIZA Broadcast","duration":2400,"master_url":"https://cdn.uliza.jp/master.m3u8"}`
	info, err := ParsePlayerJSON(raw, "default-player", "https://player-api.p.uliza.jp/v1/players/default-player")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "ULIZA Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePlayerJSON(`{}`, "x", "https://uliza.jp"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
