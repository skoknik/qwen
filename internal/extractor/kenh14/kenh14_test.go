package kenh14

import (
	"net/url"
	"testing"
)

func TestKenh14AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://video.kenh14.vn/video/clip-am-nhac-342561.chn")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Clip Âm Nhạc"><meta property="og:image" content="https://kenh14cdn.com/p.jpg"><div data-vid="https://vcplayer.mediacdn.vn/342561.mp4"></div>`
	info, err := ParsePageHTML(html, "342561", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Clip Âm Nhạc" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
