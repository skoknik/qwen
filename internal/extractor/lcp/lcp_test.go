package lcp

import (
	"net/url"
	"testing"
)

func TestLCPAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://lcp.fr/programmes/questions-au-gouvernement/seance-du-jour")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для LCP")
	}
	payload := []byte(`{"id":"456789","title":"Questions au gouvernement","duration":3600,"poster":"https://lcp.fr/p.jpg","hls_url":"https://cdn.lcp.fr/456789.m3u8"}`)
	info, err := ParseVideoJSON(payload, "456789", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Questions au gouvernement" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
