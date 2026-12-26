package mx3

import (
	"net/url"
	"testing"
)

func TestMx3AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://mx3.ch/t/1a2B")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Swiss Indie Track"><meta property="og:image" content="https://mx3.ch/p.jpg"><div data-audio-url="https://cdn.mx3.ch/tracks/1a2B.mp3"></div>`
	info, err := ParsePageHTML(html, "1a2B", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Swiss Indie Track" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
}
