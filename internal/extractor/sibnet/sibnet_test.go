package sibnet

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://video.sibnet.ru/shell.php?videoid=4912345")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true для shell.php")
	}
	u2, _ := url.Parse("https://video.sibnet.ru/video4912345-episode/")
	if !e.Accept(u2) {
		t.Fatal("ожидалось Accept=true для /videoID")
	}
}

func TestParseShellHTML(t *testing.T) {
	html := `<meta property="og:title" content="Episode 01"><script>player.src([{src: "/v/abc/4912345.mp4", type: "video/mp4"}]);</script>`
	info, err := ParseShellHTML(html, "4912345", "https://video.sibnet.ru/video4912345")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Episode 01" || info.Formats[0].URL != "https://video.sibnet.ru/v/abc/4912345.mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
