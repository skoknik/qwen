package rbgtum

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://live.rbg.tum.de/w/in0001/41234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://live.rbg.tum.de/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseStreamJSON(t *testing.T) {
	raw := `{"name":"Lecture 04: Graphs","course":"IN0001","duration":5400,"combined":"https://live.rbg.tum.de/41234/comb.m3u8","slides":"https://live.rbg.tum.de/41234/pres.m3u8"}`
	info, err := ParseStreamJSON(raw, "41234", "https://live.rbg.tum.de/w/in0001/41234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "IN0001" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseStreamJSON(`{}`, "1", "https://live.rbg.tum.de"); err == nil {
		t.Fatal("expected error for empty streams")
	}
}
