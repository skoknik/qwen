package espn

import (
	"net/url"
	"testing"
)

func TestESPNParseClipJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.espn.com/video/clip/_/id/40123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL espn.com/video/clip/_/id/...")
	}
	raw := []byte(`{"videos":[{"id":40123456,"headline":"Top 10 Plays","duration":180,"links":{"source":{"HLS":{"href":"https://cdn.espn.com/40123456.m3u8"},"HD":{"href":"https://cdn.espn.com/40123456_hd.mp4"}}}}]}`)
	info, err := ParseClipJSON(raw, "40123456", u.String())
	if err != nil {
		t.Fatalf("ParseClipJSON: %v", err)
	}
	if info.Title != "Top 10 Plays" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
