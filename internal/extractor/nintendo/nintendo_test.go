package nintendo

import (
	"net/url"
	"testing"
)

func TestNintendoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nintendo.com/us/nintendo-direct/06-18-2024/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Nintendo")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Nintendo Direct 6.18.2024","thumbnailUrl":"https://assets.nintendo.com/d.jpg","contentUrl":"https://cdn.nintendo.com/direct.m3u8"}</script>`)
	info, err := ParsePageHTML(html, "06-18-2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Nintendo Direct 6.18.2024" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
