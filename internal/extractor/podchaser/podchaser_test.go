package podchaser

import (
	"net/url"
	"testing"
)

func TestPodchaserAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.podchaser.com/podcasts/lex-fridman-podcast-720604/episodes/systems-engineering-210987654")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"210987654","title":"Systems Engineering","length":7200,"imageUrl":"https://cdn.podchaser.com/i.jpg","audioUrl":"https://media.blubrry.com/ep.mp3"}`)
	info, err := ParseEpisodeJSON(raw, "210987654", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Systems Engineering" || info.Duration != 7200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
