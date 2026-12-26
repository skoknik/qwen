package motorsport

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.motorsport.com/f1/video/race-highlights/654321/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseLDJSON(t *testing.T) {
	sample := []byte(`{"name":"F1 Highlights","description":"Qualifying","thumbnailUrl":"https://cdn.motorsport.com/t.jpg","contentUrl":"https://cdn.motorsport.com/654321.mp4"}`)
	info, err := ParseLDJSON(sample, "654321", "https://www.motorsport.com/f1/video/race-highlights/654321/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "F1 Highlights" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
