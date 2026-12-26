package joj

import (
	"net/url"
	"testing"
)

func TestJojAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://media.joj.sk/embed/a388ec4c-6019-4a4a-9312-b1bee194e932")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	xml := `<video title="Noviny TV JOJ" large_image="https://img.joj.sk/p.jpg"><file path="https://nn.geo.joj.sk/live/a388ec4c.m3u8"/></video>`
	info, err := ParseVideoXML(xml, "a388ec4c-6019-4a4a-9312-b1bee194e932", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Noviny TV JOJ" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
