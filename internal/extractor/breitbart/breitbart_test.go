package breitbart

import (
	"net/url"
	"testing"
)

func TestBreitbartAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.breitbart.com/clips/2024/03/15/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Breitbart")
	}
	html := []byte(`<div data-video-id="AbCd1234"></div><script type="application/ld+json">{"@type":"VideoObject","name":"Sample Clip","thumbnailUrl":"https://media.breitbart.com/t.jpg"}</script>`)
	info, err := ParsePageHTML(html, "sample-clip", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != "AbCd1234" || info.Title != "Sample Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
