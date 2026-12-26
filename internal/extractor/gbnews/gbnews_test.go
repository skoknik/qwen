package gbnews

import (
	"net/url"
	"testing"
)

func TestGBNewsAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.gbnews.com/news/uk-briefing-update")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script id="__NEXT_DATA__">{"props":{"pageProps":{"article":{"id":"gb-91","headline":"UK Briefing","subheadline":"Summary","duration":245.5,"thumbnail":"https://img.gbnews.com/t.jpg","streamUrl":"https://cdn.gbnews.com/91/master.m3u8"}}}}</script>`
	info, err := ParsePageHTML(html, "uk-briefing-update", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "gb-91" || info.Title != "UK Briefing" || info.Duration != 245.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
