package folketinget

import (
	"net/url"
	"testing"
)

func TestFolketingetAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.ft.dk/aktuelt/webtv/video/20231/salen/1945011.aspx")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<h1>Møde i salen</h1><script>var stream = "https://cdn.ft.dk/webtv/1945011.m3u8";</script>`
	info, err := ParsePageHTML(html, "1945011", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Møde i salen" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
