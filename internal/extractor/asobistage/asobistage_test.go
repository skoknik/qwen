package asobistage

import (
	"net/url"
	"testing"
)

func TestAsobiStageAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://asobistage.asobistore.jp/event/live2025/player/day1")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"event_title":"Live Concert Day 1","poster":"https://cdn.asobistore.jp/p.jpg","is_live":true,"stream_url":"https://cdn.asobistore.jp/day1.m3u8"}`
	info, err := ParseStreamJSON(raw, "live2025_day1", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Live Concert Day 1" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
