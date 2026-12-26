package dhm

import (
	"net/url"
	"testing"
)

func TestDHMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.dhm.de/filmarchiv/die-filme/the-marshallplan-at-work")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<h1>The Marshallplan at Work</h1><source src="https://www.dhm.de/fileadmin/film/marshall.mp4" type="video/mp4">`
	info, err := ParsePageHTML(html, "the-marshallplan-at-work", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "The Marshallplan at Work" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
