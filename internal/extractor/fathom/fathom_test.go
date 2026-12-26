package fathom

import (
	"net/url"
	"testing"
)

func TestFathomAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://fathom.video/share/AbC123xYz789")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Fathom")
	}
	payload := []byte(`{"id":"AbC123xYz789","title":"Sprint Review","duration":1840,"thumbnail_url":"https://fathom.video/t.jpg","host_name":"Anna","hls_url":"https://cdn.fathom.video/AbC123.m3u8"}`)
	info, err := ParseShareJSON(payload, "AbC123xYz789", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Sprint Review" || info.Duration != 1840 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
