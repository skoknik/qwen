package abc

import (
	"net/url"
	"testing"
)

func TestABCParseIview(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://iview.abc.net.au/video/NU2401H001S00")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL iview.abc.net.au/video/...")
	}
	raw := []byte(`{"episodeHouseNumber":"NU2401H001S00","title":"Four Corners","duration":2700,"playlist":[{"type":"program","streams":{"hls":{"1080":"https://iview.akamaized.net/master.m3u8"}}}]}`)
	info, err := ParseIviewProgram(raw, "NU2401H001S00", u.String())
	if err != nil {
		t.Fatalf("ParseIviewProgram: %v", err)
	}
	if info.Title != "Four Corners" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
