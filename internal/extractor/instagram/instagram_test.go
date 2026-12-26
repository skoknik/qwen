package instagram

import (
	"net/url"
	"testing"
)

func TestInstagramParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.instagram.com/reel/Cx12345AbCd/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL reel Instagram")
	}

	body := `<meta property="og:title" content="Go Reel"><meta property="og:image" content="https://cdn.ig/t.jpg">
	<script>window.__data = {"video_url":"https:\/\/scontent.cdninstagram.com\/v.mp4?a=1\u0026b=2"};</script>`

	info, err := ParseHTML(body, "Cx12345AbCd", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Go Reel" || info.Formats[0].URL != "https://scontent.cdninstagram.com/v.mp4?a=1&b=2" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
