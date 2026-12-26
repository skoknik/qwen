package laracasts

import (
	"net/url"
	"testing"
)

func TestLaracastsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://laracasts.com/series/laravel-11-from-scratch/episodes/1")
	if !e.Accept(u) {
		t.Fatal("expected laracasts episode URL to be accepted")
	}
	html := `<meta property="og:title" content="Episode 1: Setup"><script>window.episode = {"vimeo_id":"918273645"};</script>`
	info, err := ParseEpisodeHTML(html, "laravel-11-from-scratch", "1", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeHTML error: %v", err)
	}
	if info.Title != "Episode 1: Setup" || len(info.Formats) != 1 || info.Formats[0].ID != "vimeo" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
