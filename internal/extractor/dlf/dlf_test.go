package dlf

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.deutschlandfunk.de/nachrichten-100.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseAudioJSON(t *testing.T) {
	sample := []byte(`{"title":"Nachrichten","description":"Tagesbericht","duration":300,"audioUrl":"https://podcast-mp3.dradio.de/dlf.mp3"}`)
	info, err := ParseAudioJSON(sample, "100", "https://www.deutschlandfunk.de/nachrichten-100.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Nachrichten" || info.Formats[0].Ext != "mp3" || info.Formats[0].HasVideo {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
