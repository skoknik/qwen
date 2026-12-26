package massengeschmacktv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://massengeschmack.tv/play/fktv202")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://massengeschmack.tv/live")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	raw := `{"title":"Fernsehkritik-TV 202","duration":3120,"mp4":"https://cdn.massengeschmack.tv/fktv202.mp4"}`
	info, err := ParseEpisodeJSON(raw, "fktv202", "https://massengeschmack.tv/play/fktv202")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Fernsehkritik-TV 202" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseEpisodeJSON(`{}`, "x", "https://massengeschmack.tv"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
