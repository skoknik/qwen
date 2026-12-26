package disney

import (
	"net/url"
	"testing"
)

func TestDisneyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.disney.com/watch/mickey-mouse-short-4f9a1b2c")
	if !e.Accept(u) {
		t.Fatal("expected disney watch URL to be accepted")
	}
	html := `<script>Grill.burger = {"stack":[{"data":[{"id":"4f9a1b2c","title":"Mickey Short","duration_sec":215,"flavors":[{"format":"mp4","url":"https://cdn.video.disney.com/4f9a1b2c.mp4","width":1280,"height":720}]}]}]};</script>`
	info, err := ParseGrillHTML(html, "4f9a1b2c", u.String())
	if err != nil {
		t.Fatalf("ParseGrillHTML error: %v", err)
	}
	if info.Title != "Mickey Short" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
