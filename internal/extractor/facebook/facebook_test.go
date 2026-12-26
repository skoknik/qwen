package facebook

import (
	"net/url"
	"testing"
)

func TestFacebookParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.facebook.com/watch/?v=123456789012345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL Facebook watch")
	}

	html := `<meta property="og:title" content="Demo FB Clip">
	<script>{"browser_native_hd_url":"https:\/\/video.fbcdn.net\/hd.mp4?x=1\u0026y=2","browser_native_sd_url":"https:\/\/video.fbcdn.net\/sd.mp4"}</script>`

	info, err := ParseHTML(html, "123456789012345", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if len(info.Formats) != 2 || info.Formats[0].ID != "hd" || info.Formats[0].URL != "https://video.fbcdn.net/hd.mp4?x=1&y=2" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
