package apa

import (
	"net/url"
	"testing"
)

func TestAPAAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://uvp.apa.at/embed/293f6d17-692a-44e3-9fd5-7b178f3a1029")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<title>APA Pressekonferenz</title><script>var sources = [{"hls":"https://uvp-cdn.apa.at/clip.m3u8","mp4":"https://uvp-cdn.apa.at/clip.mp4"}];</script>`
	info, err := ParseEmbedHTML(html, "293f6d17-692a-44e3-9fd5-7b178f3a1029", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "APA Pressekonferenz" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
