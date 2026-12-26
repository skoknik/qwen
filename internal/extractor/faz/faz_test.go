package faz

import (
	"net/url"
	"testing"
)

func TestFAZAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.faz.net/aktuell/politik/video-kommentar-19712345.html")
	if !e.Accept(u) {
		t.Fatal("expected FAZ URL to be accepted")
	}
	raw := []byte(`<VIDEO><HEADLINE>FAZ Kommentar</HEADLINE><DURATION>160</DURATION><ENCODINGS><ENCODING><FILENAME>https://media.faz.net/19712345_hd.mp4</FILENAME><WIDTH>1280</WIDTH><HEIGHT>720</HEIGHT></ENCODING></ENCODINGS></VIDEO>`)
	info, err := ParseVideoXML(raw, "19712345", u.String())
	if err != nil {
		t.Fatalf("ParseVideoXML error: %v", err)
	}
	if info.Title != "FAZ Kommentar" || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
