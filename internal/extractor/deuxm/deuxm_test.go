package deuxm

import (
	"net/url"
	"testing"
)

func TestDeuxMAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://2m.ma/fr/replay/jt-20h-98765")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для 2M")
	}
	payload := []byte(`{"id":"98765","title":"JT 20H","duration":1800,"stream_url":"https://cdn.2m.ma/jt/master.m3u8"}`)
	info, err := ParseVideoJSON(payload, "98765", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "JT 20H" || info.Duration != 1800 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
