package younow

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.younow.com/broadcaster1/12345678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.younow.com/explore")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseBroadcastJSON(t *testing.T) {
	raw := `{"broadcastId":"12345678","title":"Live Q&A","username":"broadcaster1","is_live":true,"hls":"https://hls.younow.com/12345678.m3u8"}`
	info, err := ParseBroadcastJSON(raw, "12345678", "https://www.younow.com/broadcaster1/12345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Live Q&A" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseBroadcastJSON(`{}`, "x", "https://www.younow.com"); err == nil {
		t.Fatal("expected error for missing hls")
	}
}
