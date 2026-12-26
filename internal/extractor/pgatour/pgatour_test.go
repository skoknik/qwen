package pgatour

import (
	"net/url"
	"testing"
)

func TestPGATourAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.pgatour.com/video/highlights/6345678901112/final-round")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для PGA TOUR")
	}
	payload := []byte(`{"id":"6345678901112","name":"Final Round Highlights","duration":360000,"sources":[{"src":"https://cdn.pgatour.com/v.m3u8","type":"application/x-mpegURL"}]}`)
	info, err := ParsePlaybackJSON(payload, "6345678901112", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Final Round Highlights" || info.Duration != 360 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
