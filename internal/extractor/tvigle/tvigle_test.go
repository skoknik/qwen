package tvigle

import (
	"net/url"
	"testing"
)

func TestTvigleAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tvigle.ru/video/5304210/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Tvigle")
	}
	payload := []byte(`{"playlist":{"items":[{"id":5304210,"title":"Tvigle Demo","durationMilliseconds":150000,"img":"https://tvigle.ru/i.jpg","videos":{"mp4":{"720p":"https://cdn.tvigle.ru/720.mp4"}}}]}}`)
	info, err := ParsePlayJSON(payload, "5304210", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Tvigle Demo" || info.Duration != 150 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
