package ina

import (
	"net/url"
	"testing"
)

func TestINAAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ina.fr/ina-eclaire-actu/video/I00012345/archive-historique")
	if !e.Accept(u) {
		t.Fatal("expected INA URL to be accepted")
	}
	raw := []byte(`<rss><channel><item><title>Archive INA 1969</title><description>Historique</description><content url="https://mp4.ina.fr/I00012345.mp4" duration="320" width="1280" height="720"/></item></channel></rss>`)
	info, err := ParseMRSS(raw, "I00012345", u.String())
	if err != nil {
		t.Fatalf("ParseMRSS error: %v", err)
	}
	if info.Title != "Archive INA 1969" || info.Duration != 320 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
