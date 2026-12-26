package stageplus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.stage-plus.com/video/vod_concert_9M8N7B6V")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.stage-plus.com/discover")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"title":"Mahler Symphony No. 5","duration":4320,"hlsUrl":"https://cdn.stage-plus.com/mahler5.m3u8","dashUrl":"https://cdn.stage-plus.com/mahler5.mpd"}`
	info, err := ParseStreamJSON(raw, "vod_concert_9M8N7B6V", "https://www.stage-plus.com/video/vod_concert_9M8N7B6V")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Mahler Symphony No. 5" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "x", "https://www.stage-plus.com"); err == nil {
		t.Fatal("expected error for empty streams")
	}
}
