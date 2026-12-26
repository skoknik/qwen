package nzonscreen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nzonscreen.com/title/goodbye-pork-pie-1981")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.nzonscreen.com/about")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Goodbye Pork Pie","duration":185.5,"hires":"https://cdn.nzonscreen.com/hi.mp4","lores":"https://cdn.nzonscreen.com/lo.mp4"}`
	info, err := ParseVideoJSON(raw, "goodbye-pork-pie-1981", "https://www.nzonscreen.com/title/goodbye-pork-pie-1981")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Goodbye Pork Pie" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.nzonscreen.com"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
