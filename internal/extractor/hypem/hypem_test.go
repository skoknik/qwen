package hypem

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://hypem.com/track/2abc9/Indie-Track")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseSourceJSON(t *testing.T) {
	sample := []byte(`{"itemid":"2abc9","title":"Indie Track","artist":"The Band","time":198,"url":"https://cdn.hypem.com/2abc9.mp3"}`)
	info, err := ParseSourceJSON(sample, "2abc9", "https://hypem.com/track/2abc9/Indie-Track")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Indie Track" || info.Artist != "The Band" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
