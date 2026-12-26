package pandatv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pandalive.co.kr/live/play/bj_sample")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.pandalive.co.kr/ranking")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParsePlayJSON(t *testing.T) {
	raw := `{"media":{"title":"Seoul Live","userNick":"BJ"},"PlayList":{"hls":[{"url":"https://cdn.pandalive.co.kr/live.m3u8"}]}}`
	info, err := ParsePlayJSON(raw, "bj_sample", "https://www.pandalive.co.kr/live/play/bj_sample")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Seoul Live" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParsePlayJSON(`{}`, "x", "https://www.pandalive.co.kr"); err == nil {
		t.Fatal("expected error for missing hls")
	}
}
