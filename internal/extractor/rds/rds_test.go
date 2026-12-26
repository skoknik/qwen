package rds

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rds.ca/videos/hockey/lnh-resume-3.1456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseContentJSON(t *testing.T) {
	sample := []byte(`{"Id":1456789,"Name":"LNH Résumé","Desc":"Match du soir","Duration":215,"HlsUrl":"https://cdn.rds.ca/master.m3u8"}`)
	info, err := ParseContentJSON(sample, "3.1456789", "https://www.rds.ca/videos/hockey/lnh-resume-3.1456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "LNH Résumé" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
