package tweakers

import (
	"net/url"
	"testing"
)

func TestTweakersAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://tweakers.net/video/24680/gpu-review.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"items":[{"title":"GPU Review","description":"Benchmarks","duration":540,"poster":"https://tweakers.net/i.jpg","locations":{"progressive":[{"src":"https://cdn.tweakers.net/24680.mp4","width":1920,"height":1080}]}}]}`)
	info, err := ParsePlaylistJSON(raw, "24680", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "GPU Review" || info.Duration != 540 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
