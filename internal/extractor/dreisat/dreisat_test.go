package dreisat

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.3sat.de/wissen/nano/nano-sendung-100.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseDocumentJSON(t *testing.T) {
	sample := []byte(`{"title":"nano Sendung","leadParagraph":"Wissenschaft","duration":1740,"streams":[{"url":"https://cdn.3sat.de/master.m3u8","quality":"hls","type":"hls"},{"url":"https://cdn.3sat.de/720.mp4","quality":"veryhigh","type":"mp4"}]}`)
	info, err := ParseDocumentJSON(sample, "nano-sendung-100", "https://www.3sat.de/wissen/nano/nano-sendung-100.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "nano Sendung" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
