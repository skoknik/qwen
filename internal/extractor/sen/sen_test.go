package sen

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.sen.com.au/programs/whateley")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.sen.com.au/news")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseProgramJSON(t *testing.T) {
	raw := `{"id":"sen7","title":"Whateley Show","duration":3600,"audio_url":"https://cdn.sen.com.au/sen7.mp3"}`
	info, err := ParseProgramJSON(raw, "whateley", "https://www.sen.com.au/programs/whateley")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "sen7" || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseProgramJSON(`{}`, "x", "https://www.sen.com.au"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
