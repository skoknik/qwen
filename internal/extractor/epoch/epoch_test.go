package epoch

import (
	"net/url"
	"testing"
)

func TestEpochAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.theepochtimes.com/epochtv/american-thought-leaders-5501")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script type="application/ld+json">{"@type":"VideoObject","name":"Special Report","description":"Interview","thumbnailUrl":"https://img.theepochtimes.com/t.jpg","contentUrl":"https://cdn.theepochtimes.com/5501.m3u8"}</script>`
	info, err := ParsePageHTML(html, "american-thought-leaders-5501", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Special Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
