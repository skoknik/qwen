package cineverse

import (
	"net/url"
	"testing"
)

func TestCineverseAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cineverse.com/details/APP0001234")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Cineverse")
	}
	payload := []byte(`{"id":"APP0001234","title":"Indie Feature","duration":5400,"posterUrl":"https://cdn.cineverse.com/p.jpg","streamUrl":"https://cdn.cineverse.com/v/master.m3u8","subtitles":[{"lang":"en","url":"https://cdn.cineverse.com/en.vtt"}]}`)
	info, err := ParseDetailsJSON(payload, "APP0001234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Indie Feature" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
