package tumblr

import (
	"net/url"
	"testing"
)

func TestTumblrParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.tumblr.com/pixelartblog/741852963012345678")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tumblr.com/<blog>/<post_id>")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Animated Loop"/></head><body><video><source src="https://va.media.tumblr.com/tumblr_s9a8b7c6_720.mp4" type="video/mp4"></video></body></html>`
	info, err := ParseWebpage(htmlDoc, "741852963012345678", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Animated Loop" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
