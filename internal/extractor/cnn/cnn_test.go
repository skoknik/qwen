package cnn

import (
	"net/url"
	"testing"
)

func TestCNNParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://edition.cnn.com/videos/world/2026/01/01/sample-report.cnn")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cnn.com/videos/...")
	}
	body := `<meta property="og:title" content="Breaking Report"><script>var src = "https://cdn.cnn.com/clip/index.m3u8";</script>`
	info, err := ParseHTML(body, "sample-report", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Breaking Report" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
