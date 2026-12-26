package toggle

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mewatch.sg/watch/Channel-5-News-E1-345678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.mewatch.sg/live-tv")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseItemJSON(t *testing.T) {
	raw := `{"title":"Channel 5 News","duration":1800,"hls":"https://cdn.mewatch.sg/345678.m3u8"}`
	info, err := ParseItemJSON(raw, "345678", "https://www.mewatch.sg/watch/Channel-5-News-E1-345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Channel 5 News" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseItemJSON(`{}`, "x", "https://www.mewatch.sg"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
