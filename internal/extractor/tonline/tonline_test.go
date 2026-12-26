package tonline

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.t-online.de/tv/news/politik/id_10045678/aktueller-bericht.html")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.t-online.de/wetter/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Aktueller Bericht","duration":125,"mp4":"https://cdn.t-online.de/10045678.mp4"}`
	info, err := ParseVideoJSON(raw, "10045678", "https://www.t-online.de/tv/news/politik/id_10045678/aktueller-bericht.html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Aktueller Bericht" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "x", "https://www.t-online.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
