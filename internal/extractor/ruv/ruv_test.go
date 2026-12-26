package ruv

import (
	"net/url"
	"testing"
)

func TestRUVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ruv.is/sjonvarp/spila/frettir/30762/98ab12")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для RÚV")
	}
	payload := []byte(`{"title":"Fréttir","image":"https://cdn.ruv.is/i.jpg","episodes":[{"id":"98ab12","title":"Fréttir 19:00","duration":1800,"file":"https://cdn.ruv.is/98ab12.m3u8","subtitles":[{"name":"is","value":"https://cdn.ruv.is/98ab12.vtt"}]}]}`)
	info, err := ParseProgramJSON(payload, "98ab12", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Fréttir 19:00" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
