package camfm

import (
	"net/url"
	"testing"
)

func TestCamFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.camfm.co.uk/shows/the-breakfast-show")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<h1>The Breakfast Show</h1><a href="https://audio.camfm.co.uk/episodes/breakfast.mp3">Listen</a>`
	info, err := ParsePageHTML(html, "the-breakfast-show", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "The Breakfast Show" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
