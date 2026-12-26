package godresource

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.godresource.com/video/gr_12345")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.godresource.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"Sunday Broadcast","channelName":"GR","isLive":true,"streamUrl":"https://cdn.godresource.com/live.m3u8"}`
	info, err := ParseStreamJSON(raw, "gr_12345", "https://www.godresource.com/video/gr_12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sunday Broadcast" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://www.godresource.com"); err == nil {
		t.Fatal("expected error for missing streamUrl")
	}
}
