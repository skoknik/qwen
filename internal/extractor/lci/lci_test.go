package lci

import (
	"net/url"
	"testing"
)

func TestLCIAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tf1info.fr/international/journal-lci-2298765.html")
	if !e.Accept(u) {
		t.Fatal("expected LCI/TF1Info URL to be accepted")
	}
	raw := []byte(`{"delivery":{"url":"https://cdn.tf1.fr/2298765/master.m3u8","format":"hls"},"media":{"title":"Journal LCI","duration":480}}`)
	info, err := ParseMediaInfoJSON(raw, "2298765", u.String())
	if err != nil {
		t.Fatalf("ParseMediaInfoJSON error: %v", err)
	}
	if info.Title != "Journal LCI" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
