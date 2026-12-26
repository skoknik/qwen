package expressen

import (
	"net/url"
	"testing"
)

func TestExpressenAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.expressen.se/tv/nyheter/stockholm-rapport/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>window.__VIDEO_DATA__ = {"videoId":"exp-101","title":"Stockholm Rapport","description":"Nyheter","videoTotalSeconds":215,"image":"https://static.expressen.se/i.jpg","streamUrl":"https://cdn.expressen.se/101.m3u8"};</script>`
	info, err := ParsePageHTML(html, "stockholm-rapport", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "exp-101" || info.Duration != 215 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
