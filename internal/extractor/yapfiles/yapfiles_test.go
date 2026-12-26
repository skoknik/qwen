package yapfiles

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.yapfiles.ru/show/3123456/clip.mp4.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlayerJSON(t *testing.T) {
	sample := []byte(`{"player":{"title":"Road Clip","length":45.2,"poster":"https://yapfiles.ru/p.jpg","playlist":[{"file":"https://cdn.yapfiles.ru/sd.mp4","hd":"https://cdn.yapfiles.ru/hd.mp4"}]}}`)
	info, err := ParsePlayerJSON(sample, "3123456", "https://www.yapfiles.ru/show/3123456/clip.mp4.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Road Clip" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
