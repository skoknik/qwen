package kth

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://play.kth.se/media/Algorithms+Lecture+1/0_abcd1234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://play.kth.se/channels")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Algorithms Lecture 1","duration":2850,"hlsUrl":"https://cdn.play.kth.se/0_abcd1234.m3u8"}`
	info, err := ParseVideoJSON(raw, "0_abcd1234", "https://play.kth.se/media/Algorithms+Lecture+1/0_abcd1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Algorithms Lecture 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://play.kth.se"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
