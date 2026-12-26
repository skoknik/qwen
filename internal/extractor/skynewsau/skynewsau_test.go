package skynewsau

import (
	"net/url"
	"testing"
)

func TestSkyNewsAUAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.skynews.com.au/australia-news/breaking/0123456789abcdef0123456789abcdef")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Sky News AU")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Canberra Briefing","thumbnailUrl":"https://cdn.skynews.com.au/t.jpg","contentUrl":"https://cdn.skynews.com.au/v.m3u8"}</script>`)
	info, err := ParsePageHTML(html, "0123456789abcdef0123456789abcdef", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Canberra Briefing" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
