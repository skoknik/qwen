package reuters

import (
	"net/url"
	"testing"
)

func TestReutersParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.reuters.com/video/watch/idRW123456")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL reuters.com/video/...")
	}
	html := []byte(`<script>Fusion.globalContent={"id":"RW123456","title":"Global News","streams":[{"url":"https://cdn.reuters.com/RW123456.m3u8"}]};</script>`)
	info, err := ParsePage(html, u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.ID != "RW123456" || info.Title != "Global News" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
