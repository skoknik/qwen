package fox9

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.fox9.com/video/1456789")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVideoJSON(t *testing.T) {
	sample := []byte(`{"title":"Weather Update","description":"Evening forecast","duration":185,"m3u8":"https://cdn.fox9.com/master.m3u8"}`)
	info, err := ParseVideoJSON(sample, "1456789", "https://www.fox9.com/video/1456789")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Weather Update" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
