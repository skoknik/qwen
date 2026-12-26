package huffpost

import (
	"net/url"
	"testing"
)

func TestHuffPostAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.huffpost.com/entry/climate-report_n_5f4d3c2b1a0e9d8c7b6a5f4e")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script type="application/ld+json">{"@type":"VideoObject","name":"Climate Report","description":"Details","thumbnailUrl":"https://img.huffpost.com/a.jpg","contentUrl":"https://cdn.huffpost.com/v.mp4"}</script>`
	info, err := ParsePageHTML(html, "5f4d3c2b1a0e9d8c7b6a5f4e", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Climate Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
