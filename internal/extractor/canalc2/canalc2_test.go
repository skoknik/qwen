package canalc2

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.canalc2.tv/video/15432")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoHTML(t *testing.T) {
	html := `<h2 class="titre">Conférence Strasbourg</h2><script>file: "https://media.canalc2.tv/15432.mp4"</script>`
	info, err := ParseVideoHTML(html, "15432", "https://www.canalc2.tv/video/15432")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Conférence Strasbourg" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
