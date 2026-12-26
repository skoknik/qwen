package crtvg

import (
	"net/url"
	"testing"
)

func TestCRTVGAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.crtvg.es/tvg/a-carta/telexornal-mediodia-1234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для CRTVG")
	}
	html := []byte(`<meta property="og:title" content="Telexornal Mediodía"><meta property="og:image" content="https://img.crtvg.es/1.jpg"><video src="https://cdn.crtvg.es/vod/stream.m3u8"></video>`)
	info, err := ParsePageHTML(html, "telexornal-mediodia-1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Telexornal Mediodía" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
