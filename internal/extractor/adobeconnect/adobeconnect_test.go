package adobeconnect

import (
	"net/url"
	"testing"
)

func TestAdobeConnectAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://meet.adobeconnect.com/p9a8b7c6d5/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Adobe Connect")
	}
	html := `<title>Quarterly Briefing</title><script>var stream = "https://cdn.adobeconnect.com/rec/p9a8b7c6d5.m3u8";</script>`
	info, err := ParsePageHTML(html, "p9a8b7c6d5", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Quarterly Briefing" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
