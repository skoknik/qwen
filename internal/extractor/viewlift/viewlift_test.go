package viewlift

import (
	"net/url"
	"testing"
)

func TestViewLiftAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.viewlift.com/films/indie-feature-01")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для ViewLift")
	}
	payload := []byte(`{"video":{"gist":{"id":"vl-01","title":"Indie Feature","runtime":5400,"posterImageUrl":"https://vl.com/p.jpg"},"streamingInfo":{"videoAssets":{"hls":"https://cdn.viewlift.com/vl-01.m3u8"}}}}`)
	info, err := ParseVideoStatusJSON(payload, "vl-01", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Indie Feature" || info.Duration != 5400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
