package pinterest

import (
	"net/url"
	"testing"
)

func TestPinterestParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.pinterest.com/pin/123456789012345678/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL pinterest.com/pin/...")
	}
	body := `<meta property="og:title" content="DIY Craft"><script>{"url":"https://v1.pinimg.com/videos/mc/720p/aa/bb/cc.mp4"}</script>`
	info, err := ParseHTML(body, "123456789012345678", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "DIY Craft" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
