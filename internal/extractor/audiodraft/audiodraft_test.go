package audiodraft

import (
	"net/url"
	"testing"
)

func TestAudioDraftAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.audiodraft.com/contests/sound-logo/entries/446061")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Sonic Branding Entry"><audio src="https://cdn.audiodraft.com/entries/446061.mp3"></audio>`
	info, err := ParsePageHTML(html, "446061", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sonic Branding Entry" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
}
