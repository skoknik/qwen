package tele5

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tele5.de/mediathek/schlefaz-special")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaJSON(t *testing.T) {
	sample := []byte(`{"id":"t5-99","title":"Tele 5 Film","description":"Mediathek","duration":5400,"hls":"https://cdn.tele5.de/master.m3u8"}`)
	info, err := ParseMediaJSON(sample, "schlefaz-special", "https://www.tele5.de/mediathek/schlefaz-special")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Tele 5 Film" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
