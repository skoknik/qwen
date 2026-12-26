package craftsy

import (
	"net/url"
	"testing"
)

func TestCraftsyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.craftsy.com/class/startup-library-knitting")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Craftsy")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Startup Library: Knitting","thumbnailUrl":"https://cdn.craftsy.com/k.jpg","contentUrl":"https://cdn.craftsy.com/knitting.m3u8"}</script>`)
	info, err := ParsePageHTML(html, "startup-library-knitting", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Startup Library: Knitting" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
