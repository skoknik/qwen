package radioradicale

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.radioradicale.it/scheda/712345/conferenza-stampa")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.radioradicale.it/palinsesto")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Conferenza stampa","duration":1920,"videoUrl":"https://cdn.radioradicale.it/712345.mp4","audioUrl":"https://cdn.radioradicale.it/712345.mp3"}`
	info, err := ParseVideoJSON(raw, "712345", "https://www.radioradicale.it/scheda/712345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Conferenza stampa" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.radioradicale.it"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
