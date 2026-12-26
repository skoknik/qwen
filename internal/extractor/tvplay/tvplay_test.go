package tvplay

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.tv3.lt/episode/zinios-1045678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://play.tv3.lt/live")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"TV3 Žinios","duration":1800,"streams":{"hls":"https://cdn.mtgx.tv/1045678.m3u8","high":"https://cdn.mtgx.tv/1045678.mp4"}}`
	info, err := ParseStreamJSON(raw, "1045678", "https://play.tv3.lt/episode/zinios-1045678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "TV3 Žinios" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://play.tv3.lt"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
