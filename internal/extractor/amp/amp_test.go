package amp

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://amp.akamaized.net/feeds/video_42.json")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://amp.akamaized.net/index.html")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseFeedJSON(t *testing.T) {
	raw := `{"channel":{"item":{"guid":"amp42","title":"AMP Broadcast","duration":320,"streams":[{"url":"https://cdn.akamaized.net/42.m3u8","type":"application/x-mpegURL","height":1080}]}}}`
	info, err := ParseFeedJSON(raw, "video_42", "https://amp.akamaized.net/feeds/video_42.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "amp42" || info.Title != "AMP Broadcast" || len(info.Formats) != 1 || info.Formats[0].Ext != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseFeedJSON(`{}`, "x", "https://amp.akamaized.net"); err == nil {
		t.Fatal("expected error for empty streams")
	}
}
