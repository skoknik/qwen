package polskieradio

import (
	"net/url"
	"testing"
)

func TestPolskieRadioAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.polskieradio.pl/7/129/Artykul/3123456,audycja-wieczorna")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Polskie Radio")
	}
	payload := []byte(`{"id":"3123456","title":"Audycja Wieczorna","length":1820,"image":"https://pr.pl/i.jpg","url":"https://static.prsa.pl/3123456.mp3"}`)
	info, err := ParseEpisodeJSON(payload, "3123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Audycja Wieczorna" || info.Duration != 1820 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
