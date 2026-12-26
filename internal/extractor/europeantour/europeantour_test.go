package europeantour

import (
	"net/url"
	"testing"
)

func TestEuropeanTourAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.europeantour.com/dpworld-tour/video/dubai-desert-classic-round-4")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"et-77","title":"Dubai Desert Classic Round 4","duration":285,"thumbnail":"https://www.europeantour.com/t.jpg","streamUrl":"https://cdn.europeantour.com/77.m3u8"}`)
	info, err := ParseVideoJSON(raw, "dubai-desert-classic-round-4", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "et-77" || info.Duration != 285 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
