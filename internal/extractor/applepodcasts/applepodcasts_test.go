package applepodcasts

import (
	"net/url"
	"testing"
)

func TestApplePodcastsParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://podcasts.apple.com/us/podcast/lex-fridman-podcast/id1434243584?i=1000600000001")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL podcasts.apple.com/...")
	}
	html := []byte(`<script type="application/ld+json">{"name":"Episode 400","description":"AI talk","associatedMedia":{"contentUrl":"https://cdn.podcasts.com/ep400.mp3"}}</script>`)
	info, err := ParsePage(html, "1000600000001", u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.Title != "Episode 400" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
