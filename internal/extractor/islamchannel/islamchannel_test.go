package islamchannel

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://watch.islamchannel.tv/watch/45678901")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://watch.islamchannel.tv/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseShowJSON(t *testing.T) {
	raw := `{"title":"Evening Report","duration":1800,"hls_url":"https://stream.islamchannel.tv/45678901.m3u8"}`
	info, err := ParseShowJSON(raw, "45678901", "https://watch.islamchannel.tv/watch/45678901")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Report" || len(info.Formats) != 1 || info.Duration != 1800 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseShowJSON(`{}`, "x", "https://watch.islamchannel.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
