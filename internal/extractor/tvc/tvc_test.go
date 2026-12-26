package tvc

import (
	"net/url"
	"testing"
)

func TestTVCAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvc.ru/video/iframe/id/245678")
	if !e.Accept(u) {
		t.Fatal("expected TVC URL to be accepted")
	}
	raw := []byte(`{"title":"Выпуск новостей","duration":900,"picture":"https://cdn.tvc.ru/pic.jpg","path":{"quality":[{"url":"https://cdn.tvc.ru/245678_720.mp4","width":1280,"height":720}]}}`)
	info, err := ParseVideoJSON(raw, "245678", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Выпуск новостей" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
