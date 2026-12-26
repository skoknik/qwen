package acast

import (
	"net/url"
	"testing"
)

func TestAcastParseEpisodeJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://shows.acast.com/the-daily-tech/episodes/episode-101")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL shows.acast.com/<show>/episodes/<ep>")
	}
	raw := []byte(`{"id":"65ab12cd","title":"Episode 101","summary":"Deep tech","duration":1820.4,"url":"https://sphinx.acast.com/p/open/s/daily/e/65ab12cd/media.mp3"}`)
	info, err := ParseEpisodeJSON(raw, "episode-101", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON: %v", err)
	}
	if info.Title != "Episode 101" || info.Duration != 1820 || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
