package lastfm

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.last.fm/music/Daft+Punk/_/Instant+Crush")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseTrackHTML(t *testing.T) {
	html := `<meta property="og:title" content="Instant Crush — Daft Punk"><a data-youtube-id="a5uQMwRMHcs">Play</a>`
	info, err := ParseTrackHTML(html, "Daft Punk", "Instant Crush", "https://www.last.fm/music/Daft+Punk/_/Instant+Crush")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.ID != "a5uQMwRMHcs" || len(info.Entries) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
