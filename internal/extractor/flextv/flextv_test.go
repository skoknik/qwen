package flextv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.flextv.co.kr/channels/231569/live")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.flextv.co.kr/rankings")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"Music Live","owner":"DJ Min","sources":[{"url":"https://live.flextv.co.kr/231569.m3u8"}]}`
	info, err := ParseStreamJSON(raw, "231569", "https://www.flextv.co.kr/channels/231569/live")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsLive || info.Uploader != "DJ Min" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://www.flextv.co.kr"); err == nil {
		t.Fatal("expected error for missing sources")
	}
}
