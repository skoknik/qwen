package moviepilot

import (
	"net/url"
	"testing"
)

func TestMoviepilotAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.moviepilot.de/movies/interstellar/trailer")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"mp-55","title":"Interstellar Trailer","duration":145,"poster":"https://cdn.moviepilot.de/p.jpg","hls":"https://cdn.moviepilot.de/55.m3u8","mp4":"https://cdn.moviepilot.de/55.mp4"}`)
	info, err := ParseVideoJSON(raw, "interstellar", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "mp-55" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
