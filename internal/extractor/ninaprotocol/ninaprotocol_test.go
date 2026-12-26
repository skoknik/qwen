package ninaprotocol

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ninaprotocol.com/releases/ambient-tape-01")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ninaprotocol.com/hubs")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseReleaseJSON(t *testing.T) {
	raw := `{"release":{"metadata":{"name":"Ambient Tape 01","properties":{"artist":"Synth Lab","files":[{"uri":"https://arweave.net/tx123","type":"audio/flac","duration":260}]}}}}`
	info, err := ParseReleaseJSON(raw, "ambient-tape-01", "https://www.ninaprotocol.com/releases/ambient-tape-01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Ambient Tape 01" || len(info.Formats) != 1 || info.Formats[0].Ext != "flac" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseReleaseJSON(`{}`, "x", "https://www.ninaprotocol.com"); err == nil {
		t.Fatal("expected error for missing files")
	}
}
