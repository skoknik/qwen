package fczenit

import (
	"net/url"
	"testing"
)

func TestFCZenitAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://fc-zenit.ru/video/41044/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"41044","title":"Обзор матча Зенит","duration":425,"poster":"https://fc-zenit.ru/p.jpg","qualities":[{"url":"https://cdn.fc-zenit.ru/41044_1080.mp4","height":1080}]}`)
	info, err := ParseVideoJSON(raw, "41044", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Обзор матча Зенит" || info.Duration != 425 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
