package caracoltv

import (
	"net/url"
	"testing"
)

func TestCaracolTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.caracoltv.com/video/noticias-dia-123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для caracoltv")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Noticias Caracol","description":"Resumen","thumbnailUrl":"https://img.caracoltv.com/1.jpg","contentUrl":"https://cdn.caracoltv.com/live/master.m3u8"}</script>`)
	info, err := ParsePageHTML(html, u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Noticias Caracol" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
