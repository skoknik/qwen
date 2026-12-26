package rinsefm

import (
	"net/url"
	"testing"
)

func TestRinseFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.rinse.fm/episodes/kool-fm-live-session")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"rfm-22","title":"Kool FM Live Session","duration":7200,"featuredImage":"https://rinse.fm/i.jpg","fileUrl":"https://podcast.rinse.fm/22.mp3"}`)
	info, err := ParseEpisodeJSON(raw, "kool-fm-live-session", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "rfm-22" || info.Duration != 7200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
