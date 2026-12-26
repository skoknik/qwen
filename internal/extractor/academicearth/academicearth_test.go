package academicearth

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://academicearth.org/playlists/laws-of-nature/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlaylistHTML(t *testing.T) {
	html := `<h1>Laws of Nature</h1><iframe src="https://www.youtube.com/embed/dQw4w9WgXcQ"></iframe><iframe src="https://www.youtube.com/embed/9bZkp7q19f0"></iframe>`
	info, err := ParsePlaylistHTML(html, "laws-of-nature", "https://academicearth.org/playlists/laws-of-nature/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Laws of Nature" || len(info.Entries) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
