package aws

import (
	"net/url"
	"testing"
)

func TestAWSAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://aws.amazon.com/video/reinvent-keynote-2026")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для AWS")
	}
	payload := []byte(`{"id":"reinvent-keynote-2026","title":"re:Invent Keynote","duration":5400,"thumbnail":"https://aws.amazon.com/k.jpg","hls_url":"https://d123.cloudfront.net/keynote.m3u8"}`)
	info, err := ParseMediaJSON(payload, "reinvent-keynote-2026", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "re:Invent Keynote" || info.Duration != 5400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
