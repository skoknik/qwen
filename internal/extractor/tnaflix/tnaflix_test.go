package tnaflix

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tnaflix.com/cat/sample/video1234567")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseConfigXML(t *testing.T) {
	sample := []byte(`<root><videoConfig><quality><item><res>720p</res><videoLink>https://cdn.example.net/720.mp4</videoLink></item></quality></videoConfig></root>`)
	info, err := ParseConfigXML(sample, "1234567", "https://www.tnaflix.com/cat/sample/video1234567")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.AgeLimit != 18 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
