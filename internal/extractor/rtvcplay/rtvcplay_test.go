package rtvcplay

import (
	"net/url"
	"testing"
)

func TestRTVCPlayAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rtvcplay.co/peliculas-documentales/amazonas")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для RTVCPlay")
	}
	html := []byte(`<script type="application/ld+json">{"name":"Amazonas","image":"https://rtvcplay.co/a.jpg"}</script><script>var hls = "https://cdn.rtvcplay.co/amazonas.m3u8";</script>`)
	info, err := ParseInitialStateHTML(html, "amazonas", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Amazonas" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
