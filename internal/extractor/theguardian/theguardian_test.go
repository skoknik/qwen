package theguardian

import (
	"net/url"
	"testing"
)

func TestTheGuardianAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.theguardian.com/news/audio/2024/jun/15/today-in-focus-podcast")
	if !e.Accept(u) {
		t.Fatal("expected theguardian audio URL to be accepted")
	}
	html := `<meta property="og:title" content="Today in Focus"><audio data-source="https://audio.guim.co.uk/2024/06/15-episode.mp3"></audio>`
	info, err := ParseMediaHTML(html, "today-in-focus-podcast", u.String())
	if err != nil {
		t.Fatalf("ParseMediaHTML error: %v", err)
	}
	if info.Title != "Today in Focus" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
