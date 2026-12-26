package dvtv

import (
	"net/url"
	"testing"
)

func TestDVTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dvtv.cz/videa/rozhovor-dne")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для DVTV")
	}
	payload := []byte(`{"mediaid":"dv-7788","title":"Rozhovor dne","duration":1420,"image":"https://dvtv.cz/i.jpg","tracks":{"HLS":[{"src":"https://cdn.dvtv.cz/dv-7788.m3u8"}]}}`)
	info, err := ParseBBXPlayerJSON(payload, "dv-7788", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Rozhovor dne" || info.Duration != 1420 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
