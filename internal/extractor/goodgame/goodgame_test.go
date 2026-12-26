package goodgame

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://goodgame.ru/channel/Miker/")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true для канала GoodGame")
	}
}

func TestParseStreamJSON(t *testing.T) {
	sample := []byte(`{"id":5,"key":"Miker","status":"Live","channel":{"id":5,"title":"SC2 Cup","description":"Live match","thumb":"https://goodgame.ru/t.jpg"}}`)
	info, err := ParseStreamJSON(sample, "Miker", "https://goodgame.ru/channel/Miker/")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if !info.IsLive || info.Formats[0].URL != "https://hls.goodgame.ru/hls/5.m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
