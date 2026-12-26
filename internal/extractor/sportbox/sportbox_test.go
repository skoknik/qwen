package sportbox

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://news.sportbox.ru/Vidy_sporta/Futbol/spbvideo_NI1987654_nid_1987654_clip")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMediaJSON(t *testing.T) {
	sample := []byte(`{"title":"Обзор матча","description":"Голы","duration":315,"hls":"https://cdn.sportbox.ru/master.m3u8","mp4":"https://cdn.sportbox.ru/720.mp4"}`)
	info, err := ParseMediaJSON(sample, "1987654", "https://news.sportbox.ru/spbvideo_nid_1987654")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Обзор матча" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
