package pinkbike

import (
	"net/url"
	"testing"
)

func TestPinkbikeAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.pinkbike.com/video/402811/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Whistler Downhill Run"><meta property="og:image" content="https://ep1.pinkbike.org/p.jpg"><source data-quality="1080p" src="https://ev1.pinkbike.org/vf/402811_1080.mp4"><source data-quality="720p" src="https://ev1.pinkbike.org/vf/402811_720.mp4">`
	info, err := ParsePageHTML(html, "402811", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Whistler Downhill Run" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
