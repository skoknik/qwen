package viqeo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cdn.viqeo.tv/embed/?vid=7b4a9c2e1f08")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://viqeo.tv/contacts")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseMediaJSON(t *testing.T) {
	raw := `{"duration":75,"mediaFiles":[{"url":"https://cdn.viqeo.tv/720.mp4","type":"mp4","height":720}]}`
	info, err := ParseMediaJSON(raw, "7b4a9c2e1f08", "https://cdn.viqeo.tv/embed/?vid=7b4a9c2e1f08")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseMediaJSON(`{}`, "x", "https://viqeo.tv"); err == nil {
		t.Fatal("expected error for missing mediaFiles")
	}
}
