package sejmpl

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sejm.gov.pl/Sejm10.nsf/transmisje_arch.xsp#ABCD1234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.sejm.gov.pl/Sejm10.nsf/poslowie.xsp")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Posiedzenie Sejmu nr 12","duration":5400,"streamUrl":"https://stream.sejm.gov.pl/ABCD1234.m3u8"}`
	info, err := ParseVideoJSON(raw, "ABCD1234", "https://www.sejm.gov.pl/Sejm10.nsf/transmisje_arch.xsp#ABCD1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Posiedzenie Sejmu nr 12" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.sejm.gov.pl"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
