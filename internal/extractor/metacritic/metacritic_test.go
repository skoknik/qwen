package metacritic

import (
	"net/url"
	"testing"
)

func TestMetacriticAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.metacritic.com/movie/dune-part-two/trailers/987654")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"data":{"item":{"id":"987654","title":"Official Trailer","description":"HD","duration":152,"thumbnail":"https://img.metacritic.com/t.jpg","streamUrl":"https://cdn.metacritic.com/987654.m3u8"}}}`)
	info, err := ParseVideoJSON(raw, "987654", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Official Trailer" || info.Duration != 152 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
