package closertotruth

import (
	"net/url"
	"testing"
)

func TestCloserToTruthAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://closertotruth.com/video/why-is-there-something-rather-than-nothing")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Why Is There Something?"><meta property="og:image" content="https://cdn.closertotruth.com/p.jpg"><video data-src="https://cdn.closertotruth.com/v1/master.m3u8"></video>`
	info, err := ParsePageHTML(html, "why-is-there-something-rather-than-nothing", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Why Is There Something?" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
