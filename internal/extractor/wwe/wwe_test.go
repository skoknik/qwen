package wwe

import (
	"net/url"
	"testing"
)

func TestWWEParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.wwe.com/videos/wrestlemania-main-event-recap")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL wwe.com/videos/...")
	}
	htmlDoc := `<html><script>var cfg = {"playlist":[{"title":"Main Event Recap","duration":310,"file":"https://vod.wwe.com/recap/master.m3u8"}]};</script></html>`
	info, err := ParseWebpage(htmlDoc, "wrestlemania-main-event-recap", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Main Event Recap" || info.Duration != 310 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
