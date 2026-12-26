package kompas

import (
	"net/url"
	"testing"
)

func TestKompasAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://video.kompas.com/watch/1290445/berita-utama")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script type="application/ld+json">{"@type":"VideoObject","name":"Berita Utama","description":"Kompas update","thumbnailUrl":"https://asset.kompas.com/p.jpg","contentUrl":"https://cdn.kompas.com/1290445.m3u8"}</script>`
	info, err := ParsePageHTML(html, "1290445", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Berita Utama" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
