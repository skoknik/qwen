package s4c

import (
	"net/url"
	"testing"
)

func TestS4CAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.s4c.cymru/clic/programme/861362209")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для S4C")
	}
	payload := []byte(`{"full_prog_details":[{"programme_title":"Newyddion S4C","duration":30,"stream_url":"https://cdn.s4c.cymru/861362209.m3u8"}]}`)
	info, err := ParseProgJSON(payload, "861362209", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Newyddion S4C" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
