package blerp

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://blerp.com/soundbites/624a3b1f9c0d123456789abc")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://blerp.com/trending")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSoundbiteJSON(t *testing.T) {
	raw := `{"title":"Victory Fanfare","duration":4.5,"mp3":"https://cdn.blerp.com/624a3b1f.mp3"}`
	info, err := ParseSoundbiteJSON(raw, "624a3b1f", "https://blerp.com/soundbites/624a3b1f")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Victory Fanfare" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSoundbiteJSON(`{}`, "x", "https://blerp.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
