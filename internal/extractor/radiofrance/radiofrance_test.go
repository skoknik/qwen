package radiofrance

import (
	"net/url"
	"testing"
)

func TestRadioFranceAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.radiofrance.fr/franceinter/podcasts/le-7-10/episode-2024")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Radio France")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"RadioEpisode","name":"Le 7/10","audio":{"contentUrl":"https://media.radiofrance-podcast.net/ep.mp3"}}</script>`)
	info, err := ParsePageHTML(html, "episode-2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Le 7/10" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
