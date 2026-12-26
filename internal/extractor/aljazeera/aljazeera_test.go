package aljazeera

import (
	"net/url"
	"testing"
)

func TestAlJazeeraAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.aljazeera.com/program/start-here/2024/5/12/explainer-video")
	if !e.Accept(u) {
		t.Fatal("expected aljazeera URL to be accepted")
	}
	html := `<meta property="og:title" content="Start Here Explainer"><script>window.__DATA__ = {"videoId":"6351234567001","src":"https://vod.aljazeera.com/6351234567001/master.m3u8"};</script>`
	info, err := ParsePageHTML(html, "explainer-video", u.String())
	if err != nil {
		t.Fatalf("ParsePageHTML error: %v", err)
	}
	if info.Title != "Start Here Explainer" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
