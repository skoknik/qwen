package nitter

import (
	"net/url"
	"testing"
)

func TestNitterAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://nitter.net/golang/status/1791234567890123456")
	if !e.Accept(u) {
		t.Fatal("expected Nitter URL to be accepted")
	}
	html := []byte(`<meta property="og:description" content="Go release highlights"><video data-url="/video/enc/abc123.m3u8"></video>`)
	info, err := ParseHTML(html, "1791234567890123456", "golang", "https://nitter.net", u.String())
	if err != nil {
		t.Fatalf("ParseHTML error: %v", err)
	}
	if info.Uploader != "golang" || info.Formats[0].URL != "https://nitter.net/video/enc/abc123.m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
