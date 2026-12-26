package elpais

import (
	"net/url"
	"testing"
)

func TestElPaisAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://elpais.com/videos/2024-05-18/resumen-semanal.html")
	if !e.Accept(u) {
		t.Fatal("expected El País URL to be accepted")
	}
	html := []byte(`<meta property="og:title" content="Resumen semanal"><script>var urlVideo = "https://vdmedia.elpais.com/2024/resumen.mp4";</script>`)
	info, err := ParseHTML(html, "resumen-semanal", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Title != "Resumen semanal" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
