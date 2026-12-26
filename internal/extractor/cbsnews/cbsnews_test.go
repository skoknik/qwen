package cbsnews

import (
	"net/url"
	"testing"
)

func TestCBSNewsParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.cbsnews.com/video/evening-news-broadcast/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cbsnews.com/video/...")
	}
	html := []byte(`<script>CBSNEWS.defaultPayload = {"items":[{"id":"cbsn-1","title":"Evening News","duration":1320,"video":"https://cdn.cbsnews.com/cbsn-1.m3u8"}]};</script>`)
	info, err := ParsePage(html, u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.Title != "Evening News" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
