package nzz

import (
	"net/url"
	"testing"
)

func TestNZZAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nzz.ch/video/reportage-alpen-ld.1823456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для NZZ")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Alpen Reportage","contentUrl":"https://cdn.nzz.ch/1823456.m3u8"}</script>`)
	info, err := ParsePageHTML(html, "1823456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Alpen Reportage" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
