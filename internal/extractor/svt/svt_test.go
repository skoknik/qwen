package svt

import (
	"net/url"
	"testing"
)

func TestSVTParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.svtplay.se/video/e5A9b2c/rapport")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL svtplay.se/video/...")
	}
	raw := []byte(`{"programTitle":"Rapport","episodeTitle":"Kväll","contentDuration":1740,"videoReferences":[{"url":"https://svt.akamaized.net/master.m3u8","format":"hls"}],"subtitleReferences":[{"url":"https://svt.akamaized.net/sv.vtt","language":"sv"}]}`)
	info, err := ParseVideoJSON(raw, "e5A9b2c", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Rapport - Kväll" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
