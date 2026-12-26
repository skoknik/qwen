package worldstarhiphop

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://worldstarhiphop.com/videos/video.php?v=wshh1234567890")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoHTML(t *testing.T) {
	html := `<meta property="og:title" content="Music Video Premiere"><video><source src="https://hw-videos.worldstarhiphop.com/video.mp4" type="video/mp4"></video>`
	info, err := ParseVideoHTML(html, "wshh1234567890", "https://worldstarhiphop.com/videos/video.php?v=wshh1234567890")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Music Video Premiere" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
