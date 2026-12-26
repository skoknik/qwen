package cjsw

import (
	"net/url"
	"testing"
)

func TestCJSWAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://cjsw.com/program/freshly-squeezed/episode/20230512")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Freshly Squeezed May 12"><button data-audio-src="https://archive.cjsw.com/20230512.mp3"></button>`
	info, err := ParsePageHTML(html, "20230512", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Freshly Squeezed May 12" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
