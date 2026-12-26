package radiozet

import (
	"net/url"
	"testing"
)

func TestRadioZetAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.radiozet.pl/Podcasty/Gosc-Radia-ZET")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<div data-podcast='{"title":"Gość Radia ZET","description":"Wywiad poranny","duration":1420,"image":"https://gfx.radiozet.pl/p.jpg","audioUrl":"https://cdn.radiozet.pl/gosc.mp3"}'></div>`
	info, err := ParsePageHTML(html, "Gosc-Radia-ZET", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Gość Radia ZET" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
