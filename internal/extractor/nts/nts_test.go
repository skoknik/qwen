package nts

import (
	"net/url"
	"testing"
)

func TestNTSAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.nts.live/shows/floating-points/episodes/floating-points-12-april-2026")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"name":"Floating Points","description":"London","media":{"picture_large":"https://media.nts.live/p.jpg"},"audio_sources":[{"url":"https://stream.nts.live/fp.mp3","source":"nts"}]}`)
	info, err := ParseEpisodeJSON(raw, "floating-points-12-april-2026", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Floating Points" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
