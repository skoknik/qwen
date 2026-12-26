package cda

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cda.pl/video/12345678ab")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlayerDataJSON(t *testing.T) {
	sample := []byte(`{"video":{"id":"12345678ab","title":"Film Polski","duration":4800,"thumb":"https://cdn.cda.pl/t.jpg","file":"https://cdn.cda.pl/1080.mp4","quality":"1080p"}}`)
	info, err := ParsePlayerDataJSON(sample, "12345678ab", "https://www.cda.pl/video/12345678ab")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Film Polski" || len(info.Formats) != 1 || info.Formats[0].ID != "1080p" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
