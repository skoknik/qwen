package mir24tv

import (
	"net/url"
	"testing"
)

func TestMir24TVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://mir24.tv/video/25678901/novosti-vypusk")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>player.setup({"title":"Новости МИР 24","image":"https://mir24.tv/i.jpg","duration":900,"file":"https://cdn.mir24.tv/25678901.m3u8"});</script>`
	info, err := ParsePageHTML(html, "25678901", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Новости МИР 24" || info.Duration != 900 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
