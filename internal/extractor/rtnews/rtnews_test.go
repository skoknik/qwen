package rtnews

import (
	"net/url"
	"testing"
)

func TestRTNewsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rt.com/news/595001-global-report/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для RT News")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Global Report","thumbnailUrl":"https://cdni.rt.com/t.jpg","contentUrl":"https://cdni.rt.com/595001.mp4"}</script>`)
	info, err := ParsePageHTML(html, "595001", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Global Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
