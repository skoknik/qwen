package rtrfm

import (
	"net/url"
	"testing"
)

func TestRTRFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://rtrfm.com.au/story/morning-magazine-interview/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Morning Magazine Interview"><audio src="https://cdn.rtrfm.com.au/stories/morning.mp3"></audio>`
	info, err := ParsePageHTML(html, "morning-magazine-interview", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Morning Magazine Interview" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
}
