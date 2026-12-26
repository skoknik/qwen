package studyflix

import (
	"net/url"
	"testing"
)

func TestStudyflixAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://studyflix.de/informatik/quicksort-1322")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"1322","title":"Quicksort einfach erklaert","duration":285,"thumbnail":"https://d1g9li960vagp7.cloudfront.net/i.jpg","hlsUrl":"https://cdn.studyflix.de/1322.m3u8"}`)
	info, err := ParseVideoJSON(raw, "1322", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Quicksort einfach erklaert" || info.Duration != 285 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
