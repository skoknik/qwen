package onenewsnz

import (
	"net/url"
	"testing"
)

func TestOneNewsNZAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.1news.co.nz/2026/03/15/auckland-weather-bulletin/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"nz-42","headline":"Auckland Weather Bulletin","summary":"Forecast","duration":180,"thumbnail":"https://img.1news.co.nz/t.jpg","hlsUrl":"https://cdn.1news.co.nz/42.m3u8"}`)
	info, err := ParseArticleJSON(raw, "auckland-weather-bulletin", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "nz-42" || info.Title != "Auckland Weather Bulletin" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
