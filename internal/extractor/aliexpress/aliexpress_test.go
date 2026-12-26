package aliexpress

import (
	"net/url"
	"testing"
)

func TestAliExpressAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://live.aliexpress.com/live/2800002704436634")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script>window.runParams = {"title":"Tech Showcase Live","poster":"https://ae01.alicdn.com/p.jpg","replayUrl":"https://cloud.video.taobao.com/play/live.m3u8"};</script>`
	info, err := ParsePageHTML(html, "2800002704436634", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Tech Showcase Live" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
