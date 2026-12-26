package mlssoccer

import (
	"net/url"
	"testing"
)

func TestMLSSoccerAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.mlssoccer.com/video/highlights-inter-miami-vs-lafc")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"mls-901","title":"Highlights: Inter Miami vs LAFC","duration":415,"thumbnail":"https://images.mlssoccer.com/t.jpg","streamUrl":"https://cdn.mlssoccer.com/901.m3u8"}`)
	info, err := ParseVideoJSON(raw, "highlights-inter-miami-vs-lafc", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "mls-901" || info.Duration != 415 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
