package netzkino

import (
	"net/url"
	"testing"
)

func TestNetzkinoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.netzkino.de/filme/classic-cinema")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Netzkino")
	}
	payload := []byte(`{"id":44556,"title":"Classic Cinema","thumbnail":"https://netzkino.de/t.jpg","custom_fields":{"Streaming":["classic_cinema_hd"]}}`)
	info, err := ParseMovieJSON(payload, "classic-cinema", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Classic Cinema" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
