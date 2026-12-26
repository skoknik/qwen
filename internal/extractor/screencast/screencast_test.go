package screencast

import (
	"net/url"
	"testing"
)

func TestScreencastAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.screencast.com/t/AbCdEf1234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Screencast")
	}
	html := `<meta property="og:title" content="Bug Repro"><meta property="og:image" content="https://sc.com/i.png"><meta property="og:video" content="https://content.screencast.com/users/demo/repro.mp4">`
	info, err := ParsePageHTML(html, "AbCdEf1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Bug Repro" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
