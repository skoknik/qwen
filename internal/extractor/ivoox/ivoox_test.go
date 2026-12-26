package ivoox

import (
	"net/url"
	"testing"
)

func TestIVooxAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ivoox.com/historia-ciencia-audios-mp3_rf_98765432_1.html")
	if !e.Accept(u) {
		t.Fatal("expected ivoox URL to be accepted")
	}
	html := `<meta property="og:title" content="Historia de la Ciencia">`
	info := ParseEpisodeHTML(html, "98765432", u.String())
	if info.Title != "Historia de la Ciencia" || len(info.Formats) != 1 || info.Formats[0].URL != "https://www.ivoox.com/listen_mn_98765432_1.mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
