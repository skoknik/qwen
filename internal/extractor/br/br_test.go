package br

import (
	"net/url"
	"testing"
)

func TestBRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.br.de/mediathek/video/alpen-doku-100.html")
	if !e.Accept(u) {
		t.Fatal("expected BR URL to be accepted")
	}
	raw := []byte(`<videos><video><title>Alpen Doku</title><assets><asset type="MP4"><downloadUrl>https://cdn.br.de/alpen_1080.mp4</downloadUrl><frameWidth>1920</frameWidth><frameHeight>1080</frameHeight></asset></assets></video></videos>`)
	info, err := ParseMediaXML(raw, "100", u.String())
	if err != nil {
		t.Fatalf("ParseMediaXML error: %v", err)
	}
	if info.Title != "Alpen Doku" || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
