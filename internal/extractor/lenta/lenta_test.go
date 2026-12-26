package lenta

import (
	"net/url"
	"testing"
)

func TestLentaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://lenta.ru/news/2026/05/12/science-report/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Lenta.ru")
	}
	payload := []byte(`{"id":991234,"name":"Репортаж Lenta.ru","duration":125,"snapshot":"https://icdn.lenta.ru/s.jpg","hls_url":"https://cdn.lenta.ru/991234.m3u8"}`)
	info, err := ParseMediaJSON(payload, "991234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Репортаж Lenta.ru" || info.Duration != 125 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
