package huajiao

import (
	"net/url"
	"testing"
)

func TestHuajiaoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.huajiao.com/l/38941234")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>var _DATA = {"feed":{"title":"Live Music Show","duration":900,"image":"https://img.huajiao.com/p.jpg","m3u8":"https://cdn.huajiao.com/38941234.m3u8"},"author":{"nickname":"HostA"}};</script>`
	info, err := ParsePageHTML(html, "38941234", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Live Music Show" || info.Uploader != "HostA" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
