package telequebec

import (
	"net/url"
	"testing"
)

func TestTeleQuebecAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.telequebec.tv/documentaires/nord/44123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Télé-Québec")
	}
	payload := []byte(`{"data":{"product":{"titre":"Nord Québécois","duree":3100,"streamUrl":"https://cdn.telequebec.tv/44123.m3u8"}}}`)
	info, err := ParsePlayerJSON(payload, "44123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Nord Québécois" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
