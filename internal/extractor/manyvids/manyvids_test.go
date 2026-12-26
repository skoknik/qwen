package manyvids

import (
	"net/url"
	"testing"
)

func TestManyVidsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.manyvids.com/Video/5123456/sample-clip/")
	if !e.Accept(u) {
		t.Fatal("expected ManyVids URL to be accepted")
	}
	html := []byte(`<meta property="og:title" content="Sample Clip"><div data-video-filepath="https://cdn.manyvids.com/5123456.mp4"></div>`)
	info, err := ParseHTML(html, "5123456", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Title != "Sample Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
