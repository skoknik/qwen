package globalplayer

import (
	"net/url"
	"testing"
)

func TestGlobalPlayerAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.globalplayer.com/podcasts/episodes/7Drf9a/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"episode":{"title":"The News Agents","description":"Daily podcast","duration":2400,"imageUrl":"https://cdn.globalplayer.com/p.jpg","streamUrl":"https://audio.globalplayer.com/7Drf9a.mp3"}}}}</script>`
	info, err := ParsePageHTML(html, "episodes/7Drf9a/", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "The News Agents" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
}
