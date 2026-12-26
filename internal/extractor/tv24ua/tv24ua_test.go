package tv24ua

import (
	"net/url"
	"testing"
)

func TestTV24UAAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://24tv.ua/novyny-dnya_n2450012")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Новини дня"><meta property="og:image" content="https://24tv.ua/p.jpg"><video src="https://24tv.ua/video/2450012.mp4"></video>`
	info, err := ParsePageHTML(html, "2450012", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Новини дня" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
