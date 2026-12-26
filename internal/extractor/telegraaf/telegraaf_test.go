package telegraaf

import (
	"net/url"
	"testing"
)

func TestTelegraafAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.telegraaf.nl/video/123456789/nieuws-vandaag")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"items":[{"id":"123456789","title":"Nieuws Vandaag","duration":160,"poster":"https://img.tmg.nl/p.jpg","locations":{"adaptive":[{"src":"https://cdn.tmg.nl/123.m3u8"}],"progressive":[{"src":"https://cdn.tmg.nl/123.mp4","height":720}]}}]}`)
	info, err := ParsePlaylistJSON(raw, "123456789", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nieuws Vandaag" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
