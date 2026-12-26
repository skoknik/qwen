package camsoda

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.camsoda.com/sample_channel")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.camsoda.com/login")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTokenJSON(t *testing.T) {
	raw := `{"token":"tok123","stream_name":"demo_stream","edge_servers":["edge1.example.invalid"]}`
	info, err := ParseTokenJSON(raw, "sample_channel", "https://www.camsoda.com/sample_channel")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsLive || info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTokenJSON(`{}`, "x", "https://www.camsoda.com"); err == nil {
		t.Fatal("expected error for missing stream")
	}
}
