package beacon

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://beacon.tv/content/campaign-3-ep-99")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://beacon.tv/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseContentJSON(t *testing.T) {
	raw := `{"id":"b99","title":"Campaign Episode 99","duration":12600,"hls_url":"https://stream.beacon.tv/b99.m3u8","audio_url":"https://stream.beacon.tv/b99.m4a"}`
	info, err := ParseContentJSON(raw, "campaign-3-ep-99", "https://beacon.tv/content/campaign-3-ep-99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "b99" || len(info.Formats) != 2 || info.Duration != 12600 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseContentJSON(`{}`, "x", "https://beacon.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
