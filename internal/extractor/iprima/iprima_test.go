package iprima

import (
	"net/url"
	"testing"
)

func TestIPrimaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.iprima.cz/serialy/zoo/epizoda-1")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для iPrima")
	}
	payload := []byte(`{"title":"ZOO Epizoda 1","duration":3120,"streamInfos":[{"type":"HLS","url":"https://cdn.iprima.cz/ep1.m3u8"}]}`)
	info, err := ParsePlayJSON(payload, "epizoda-1", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "ZOO Epizoda 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
