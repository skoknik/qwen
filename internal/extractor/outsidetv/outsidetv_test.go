package outsidetv

import (
	"net/url"
	"testing"
)

func TestOutsideTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://watch.outsideonline.com/video/alpine-expedition-8a2b")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Alpine Expedition","playlist":[{"title":"Alpine Expedition","description":"Mountain climbing","duration":1800,"image":"https://cdn.jwplayer.com/p.jpg","sources":[{"file":"https://cdn.jwplayer.com/manifests/8a2b.m3u8","type":"application/vnd.apple.mpegurl"}]}]}`
	info, err := ParseMediaJSON(raw, "alpine-expedition-8a2b", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Alpine Expedition" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
