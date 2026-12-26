package podomatic

import (
	"net/url"
	"testing"
)

func TestPodomaticAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.podomatic.com/podcasts/deephouse/episodes/2024-03-10T12_00_00-07_00")
	if !e.Accept(u) {
		t.Fatal("expected podomatic episode URL to be accepted")
	}
	raw := []byte(`{"title":"Deep House Session 44","length":3600,"imageLocation":"https://assets.podomatic.net/img.jpg","mediaLocation":"https://deephouse.podomatic.com/enclosure/ep44.mp3"}`)
	info, err := ParseEmbedJSON(raw, "2024-03-10T12_00_00-07_00", "deephouse", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedJSON error: %v", err)
	}
	if info.Title != "Deep House Session 44" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
