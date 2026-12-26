package gazeta

import (
	"net/url"
	"testing"
)

func TestGazetaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gazeta.ru/video/main/2026/04/10/video_12345.shtml")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Gazeta.ru")
	}
	payload := []byte(`{"id":12345,"title":"Сюжет дня","duration":98,"preview":"https://img.gazeta.ru/p.jpg","mp4_url":"https://cdn.gazeta.ru/12345.mp4"}`)
	info, err := ParseMediaJSON(payload, "12345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Сюжет дня" || info.Duration != 98 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
