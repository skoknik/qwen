package bfi

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.bfi.org.uk/free/film/watch-london-1924-online")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseFilmJSON(t *testing.T) {
	sample := []byte(`{"id":"bfi-1924","title":"London 1924","synopsis":"Archival reel","duration":480,"hlsUrl":"https://cdn.bfi.org.uk/master.m3u8"}`)
	info, err := ParseFilmJSON(sample, "london-1924-online", "https://player.bfi.org.uk/free/film/watch-london-1924-online")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "London 1924" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
