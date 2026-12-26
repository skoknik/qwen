package xboxclips

import (
	"net/url"
	"testing"
)

func TestXboxClipsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://xboxclips.co/MasterChief/11111111-2222-3333-4444-555555555555")
	if !e.Accept(u) {
		t.Fatal("expected xboxclips URL to be accepted")
	}
	html := `<meta property="og:title" content="Halo Triple Kill"><video><source src="https://gameclipscontent-d2001.xboxlive.com/clip.mp4" type="video/mp4"></video>`
	info, err := ParseClipHTML(html, "MasterChief", "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("ParseClipHTML error: %v", err)
	}
	if info.Title != "Halo Triple Kill" || info.Uploader != "MasterChief" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
