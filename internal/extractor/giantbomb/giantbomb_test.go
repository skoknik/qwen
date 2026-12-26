package giantbomb

import (
	"net/url"
	"testing"
)

func TestGiantBombAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.giantbomb.com/shows/quick-look-hades-2/2970-22145")
	if !e.Accept(u) {
		t.Fatal("expected Giant Bomb URL to be accepted")
	}
	raw := []byte(`{"guid":"2970-22145","name":"Quick Look: Hades II","lengthSeconds":2450,"videoStreams":{"progressive_hd":"https://video.giantbomb.com/22145_hd.mp4","progressive_high":"https://video.giantbomb.com/22145_high.mp4"}}`)
	info, err := ParseVideoJSON(raw, "2970-22145", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Quick Look: Hades II" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
