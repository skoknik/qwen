package canal1

import (
	"net/url"
	"testing"
)

func TestCanal1AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://canal1.com.co/noticias/emision-central/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Canal 1")
	}
	html := `<meta property="og:title" content="Emision Central"><meta property="og:image" content="https://canal1.com.co/img.jpg"><script>var src = "https://cdn.canal1.com.co/video/master.m3u8";</script>`
	info, err := ParsePageHTML(html, "emision-central", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Emision Central" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
