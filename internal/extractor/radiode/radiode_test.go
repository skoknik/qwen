package radiode

import (
	"net/url"
	"testing"
)

func TestRadioDeAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.radio.de/s/deutschlandfunk")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"name":"Deutschlandfunk","description":"Nachrichtenradio","logo300x300":"https://cdn.radio.de/dlf.png","streams":[{"url":"https://st01.sslstream.dlf.de/dlf/01/128/mp3/stream.mp3","contentFormat":"MP3"}]}`
	info, err := ParseStationJSON(raw, "deutschlandfunk", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Deutschlandfunk" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
