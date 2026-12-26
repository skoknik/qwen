package mirrorcouk

import (
	"net/url"
	"testing"
)

func TestMirrorCoUKAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.mirror.co.uk/news/uk-news/breaking-story-31234567")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<div data-video-config='{"id":"31234567","title":"Breaking Story","description":"Report","duration":94,"poster":"https://i2.mirror.co.uk/p.jpg","src":"https://cdn.mirror.co.uk/31234567.m3u8"}'></div>`
	info, err := ParsePageHTML(html, "31234567", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Breaking Story" || info.Duration != 94 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
