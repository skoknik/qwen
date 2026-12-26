package jove

import (
	"net/url"
	"testing"
)

func TestJoVEAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.jove.com/v/51796/cell-culture-protocol")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta name="citation_title" content="Cell Culture Protocol"><meta property="og:image" content="https://www.jove.com/t.jpg"><source src="https://cdn.jove.com/video/51796.mp4" type="video/mp4">`
	info, err := ParsePageHTML(html, "51796", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Cell Culture Protocol" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
