package tv2dk

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://nyheder.tv2.dk/video/a1b2c3d4")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"a1b2c3d4","title":"Nyhederne","description":"Aftenudsendelse","duration":1500,"hlsUrl":"https://cdn.tv2.dk/master.m3u8"}`)
	info, err := ParseVideoJSON(sample, "a1b2c3d4", "https://nyheder.tv2.dk/video/a1b2c3d4")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Nyhederne" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
