package tele13

import (
	"net/url"
	"testing"
)

func TestTele13AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.t13.cl/videos/nacional/reportaje-santiago")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script type="application/ld+json">{"@type":"VideoObject","name":"Reportaje Santiago","description":"T13","thumbnailUrl":"https://s.t13.cl/i.jpg","contentUrl":"https://cdn.t13.cl/reportaje.m3u8"}</script>`
	info, err := ParsePageHTML(html, "reportaje-santiago", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Reportaje Santiago" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
