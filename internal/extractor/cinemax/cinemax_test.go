package cinemax

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cinemax.com/video/warrior-season-trailer")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"id":"cmx-1","title":"Warrior Trailer","summary":"Official preview","duration":125,"hlsUrl":"https://cdn.cinemax.com/master.m3u8"}`)
	info, err := ParseVideoJSON(sample, "warrior-season-trailer", "https://www.cinemax.com/video/warrior-season-trailer")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Warrior Trailer" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
