package npr

import (
	"net/url"
	"testing"
)

func TestNPRParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.npr.org/2025/03/12/1234567890/science-podcast")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL npr.org/YYYY/MM/DD/<id>/...")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Science Friday"/></head><body data-play-all='{"audioData":[{"uid":"1234567890","title":"Science Friday","duration":1840,"audioUrl":"https://ondemand.npr.org/anon.npr-mp3/npr/sf/2025/03/sf.mp3"}]}'></body></html>`
	info, err := ParseWebpage(htmlDoc, "1234567890", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Science Friday" || info.Duration != 1840 || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
