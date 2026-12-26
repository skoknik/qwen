package lifenews

import (
	"net/url"
	"testing"
)

func TestLifeNewsAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://life.ru/p/1654321")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"data":{"id":"1654321","title":"Сюжет Life.ru","subtitle":"Подробности","duration":115,"cover":"https://static.life.ru/c.jpg","videoUrl":"https://cdn.life.ru/1654321.mp4"}}`)
	info, err := ParsePostJSON(raw, "1654321", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Сюжет Life.ru" || info.Duration != 115 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
