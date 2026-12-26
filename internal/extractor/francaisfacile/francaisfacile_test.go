package francaisfacile

import (
	"net/url"
	"testing"
)

func TestFrancaisFacileAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://francaisfacile.rfi.fr/fr/podcasts/journal-en-fran%C3%A7ais-facile/20240501")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script data-media-source type="application/json">{"title":"Journal en français facile","description":"Édition du soir","duration":600,"sources":[{"url":"https://aod-rfi.akamaized.net/20240501.mp3","type":"audio/mpeg"}]}</script>`
	info, err := ParsePageHTML(html, "journal-20240501", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Journal en français facile" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
