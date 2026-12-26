package aol

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.aol.com/video/view/tech-brief/5f8a1b2c3d4e5f6a7b8c9d0e/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseDetailsJSON(t *testing.T) {
	sample := []byte(`{"response":{"data":{"title":"Tech Brief","description":"News clip","duration":95,"renditions":[{"url":"https://cdn.aol.com/master.m3u8","format":"m3u8","height":1080},{"url":"https://cdn.aol.com/720.mp4","format":"mp4","height":720}]}}}`)
	info, err := ParseDetailsJSON(sample, "5f8a1b2c3d4e5f6a7b8c9d0e", "https://www.aol.com/video/view/tech-brief/5f8a1b2c3d4e5f6a7b8c9d0e/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Tech Brief" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
