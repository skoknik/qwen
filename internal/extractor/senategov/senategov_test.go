package senategov

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.senate.gov/isvp/?comm=judiciary&filename=judiciary051226")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.senate.gov/senators/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Judiciary Hearing","committee":"Senate Judiciary","duration":4800,"hlsUrl":"https://senate-f.akamaihd.net/i/judiciary051226.m3u8"}`
	info, err := ParseVideoJSON(raw, "judiciary051226", "https://www.senate.gov/isvp/?filename=judiciary051226")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Senate Judiciary" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.senate.gov"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
