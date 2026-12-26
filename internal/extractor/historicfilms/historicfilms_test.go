package historicfilms

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.historicfilms.com/tapes/4728")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.historicfilms.com/search")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"New York 1965 Newsreel","duration":245,"videoUrl":"https://cdn.historicfilms.com/4728.mp4"}`
	info, err := ParseVideoJSON(raw, "4728", "https://www.historicfilms.com/tapes/4728")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "New York 1965 Newsreel" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.historicfilms.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
