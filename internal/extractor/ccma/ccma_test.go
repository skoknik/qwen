package ccma

import (
	"net/url"
	"testing"
)

func TestCCMAAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.3cat.cat/3cat/telenoticies/video/6281234/")
	if !e.Accept(u) {
		t.Fatal("expected 3Cat/CCMA URL to be accepted")
	}
	raw := []byte(`{"informacio":{"id":6281234,"titol":"Telenotícies Vespre","durada":2700000,"programa":"Telenotícies"},"media":{"url":[{"file":"https://mp4-high.ccma.cat/6281234.mp4","label":"720p"}]}}`)
	info, err := ParseMediaJSON(raw, "6281234", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Telenotícies Vespre" || info.Duration != 2700 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
