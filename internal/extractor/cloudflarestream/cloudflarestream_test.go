package cloudflarestream

import (
	"net/url"
	"testing"
)

func TestCloudflareStreamBuildInfo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://watch.cloudflarestream.com/0123456789abcdef0123456789abcdef")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cloudflarestream")
	}
	info := BuildInfo("0123456789abcdef0123456789abcdef", u.Host, u.String())
	if len(info.Formats) != 2 || info.Formats[0].Protocol != "m3u8" || info.Formats[1].Protocol != "dash" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
