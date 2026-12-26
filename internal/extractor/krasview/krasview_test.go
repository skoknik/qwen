package krasview

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://krasview.ru/video/512345")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"title":"Krasview Clip","description":"Test","duration":90,"url":"https://cdn.krasview.ru/512345.mp4"}`)
	info, err := ParseVideoJSON(sample, "512345", "https://krasview.ru/video/512345")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Krasview Clip" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
