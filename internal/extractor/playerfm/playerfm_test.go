package playerfm

import (
	"net/url"
	"testing"
)

func TestPlayerFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://player.fm/series/go-time/ep-300-stdlib")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"pfm-300","title":"Ep 300 Stdlib","duration":3600,"imageUrl":"https://cdn.player.fm/i.jpg","url":"https://cdn.changelog.com/gotime-300.mp3"}`)
	info, err := ParseEpisodeJSON(raw, "ep-300-stdlib", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "pfm-300" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
