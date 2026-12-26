package palcomp3

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.palcomp3.com.br/banda-sul/verao-acustico/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.palcomp3.com.br/top-musicas")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTrackJSON(t *testing.T) {
	raw := `{"id":"pm99","title":"Verão Acústico","artist":"Banda Sul","duration":205,"mp3_url":"https://cdn.palcomp3.com.br/pm99.mp3"}`
	info, err := ParseTrackJSON(raw, "banda-sul-verao-acustico", "https://www.palcomp3.com.br/banda-sul/verao-acustico/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "pm99" || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTrackJSON(`{}`, "x", "https://www.palcomp3.com.br"); err == nil {
		t.Fatal("expected error for missing mp3_url")
	}
}
