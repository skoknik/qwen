package nova

import (
	"net/url"
	"testing"
)

func TestNovaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tn.nova.cz/zpravodajstvi/clanek/512345-televizni-noviny")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для TV Nova")
	}
	payload := []byte(`{"id":"512345","title":"Televizni noviny","duration":2400,"poster":"https://tn.nova.cz/p.jpg","tracks":{"HLS":[{"src":"https://cdn.nova.cz/512345.m3u8"}]}}`)
	info, err := ParsePlayerConfigJSON(payload, "512345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Televizni noviny" || info.Duration != 2400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
