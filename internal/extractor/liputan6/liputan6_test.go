package liputan6

import (
	"net/url"
	"testing"
)

func TestLiputan6AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.liputan6.com/news/read/5540123/laporan-khusus")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Laporan Khusus"><meta property="og:image" content="https://cdn.liputan6.com/p.jpg"><video src="https://cdn.vidio.com/5540123.m3u8"></video>`
	info, err := ParsePageHTML(html, "5540123", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Laporan Khusus" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
