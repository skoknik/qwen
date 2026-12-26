package detik

import (
	"net/url"
	"testing"
)

func TestDetikAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://20.detik.com/detikflash/20260412-260412099/jakarta-report")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для 20Detik")
	}
	html := `<meta property="og:title" content="Jakarta Report"><meta property="og:image" content="https://cdn.detik.net.id/i.jpg"><script>var videoUrl = "https://cdnv.detik.com/260412099.m3u8";</script>`
	info, err := ParsePageHTML(html, "260412099", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Jakarta Report" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
