package ninenews

import (
	"net/url"
	"testing"
)

func TestNineNewsAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.9news.com.au/videos/national/sydney-update/11111111-2222-3333-4444-555555555555")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"11111111-2222-3333-4444-555555555555","title":"Sydney Update","duration":125,"poster":"https://imageresizer.9news.com.au/p.jpg","sources":[{"src":"https://cdn.9news.com.au/v.m3u8","type":"application/x-mpegURL","height":1080}]}`)
	info, err := ParseVideoJSON(raw, "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sydney Update" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
