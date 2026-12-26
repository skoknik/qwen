package rottentomatoes

import (
	"net/url"
	"testing"
)

func TestRottenTomatoesAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rottentomatoes.com/m/dune_part_two/trailers/Tr123456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Rotten Tomatoes")
	}
	payload := []byte(`{"publicId":"Tr123456","title":"Official Trailer","duration":162,"image":"https://rt.com/i.jpg","file":"https://cdn.rottentomatoes.com/Tr123456.m3u8"}`)
	info, err := ParseTrailerJSON(payload, "Tr123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Official Trailer" || info.Duration != 162 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
