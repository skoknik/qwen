package dropbox

import (
	"net/url"
	"strings"
	"testing"
)

func TestDropboxBuildDirectInfo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.dropbox.com/scl/fi/abc123xyz/demo.mp4?rlkey=test&dl=0")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL dropbox.com/scl/fi/...")
	}
	info := BuildDirectInfo(u, "abc123xyz")
	if info.Title != "demo" || !strings.Contains(info.Formats[0].URL, "dl=1") {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
