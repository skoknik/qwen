package hypergryph

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://monster-siren.hypergryph.com/music/514568")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://monster-siren.hypergryph.com/info")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSongJSON(t *testing.T) {
	raw := `{"data":{"cid":"514568","name":"Operation Pyrite","sourceUrl":"https://res.hypergryph.com/514568.wav","artists":["MSR"]}}`
	info, err := ParseSongJSON(raw, "514568", "https://monster-siren.hypergryph.com/music/514568")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Operation Pyrite" || info.Uploader != "MSR" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSongJSON(`{}`, "x", "https://monster-siren.hypergryph.com"); err == nil {
		t.Fatal("expected error for missing sourceUrl")
	}
}
