package toggo

import (
	"net/url"
	"testing"
)

func TestToggoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.toggo.de/folge/abenteuer-folge1-V12345")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для TOGGO")
	}
	payload := []byte(`{"data":{"id":"V12345","title":"Abenteuer Folge 1","duration":1320,"images":{"thumbnail":"https://toggo.de/t.jpg"},"manifest":{"hls":"https://cdn.toggo.de/V12345.m3u8"}}}`)
	info, err := ParseAssetJSON(payload, "V12345", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Abenteuer Folge 1" || info.Duration != 1320 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
