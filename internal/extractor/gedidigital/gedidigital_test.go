package gedidigital

import (
	"net/url"
	"testing"
)

func TestGEDIDigitalAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://video.repubblica.it/cronaca/roma-notizie/451234/452198")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Cronaca da Roma"><meta property="og:image" content="https://www.repstatic.it/p.jpg"><script>{format: 'mp4', src: 'https://media.gedidigital.it/repubblica/452198.mp4'}</script>`
	info, err := ParsePageHTML(html, "452198", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Cronaca da Roma" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
