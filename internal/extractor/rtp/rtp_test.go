package rtp

import (
	"net/url"
	"testing"
)

func TestRTPAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rtp.pt/play/p11146/e712345/telejornal")
	if !e.Accept(u) {
		t.Fatal("expected RTP Play URL to be accepted")
	}
	html := `<meta property="og:title" content="Telejornal"><script>var f = { hls: "https://streaming-ondemand.rtp.pt/nas2/share/712345/playlist.m3u8" };</script>`
	info, err := ParsePageHTML(html, "712345", u.String())
	if err != nil {
		t.Fatalf("ParsePageHTML error: %v", err)
	}
	if info.Title != "Telejornal" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
