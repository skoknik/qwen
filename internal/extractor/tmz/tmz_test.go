package tmz

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tmz.com/watch/2024-10-12-clip-id/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseLDJSON(t *testing.T) {
	sample := []byte(`{"name":"Breaking Clip","description":"News flash","thumbnailUrl":"https://imagez.tmz.com/t.jpg","contentUrl":"https://cdn.tmz.com/video.mp4"}`)
	info, err := ParseLDJSON(sample, "2024-10-12-clip-id", "https://www.tmz.com/watch/2024-10-12-clip-id/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Breaking Clip" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
