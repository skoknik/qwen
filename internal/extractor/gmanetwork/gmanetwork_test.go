package gmanetwork

import (
	"net/url"
	"testing"
)

func TestGMANetworkAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gmanetwork.com/news/video/24oras/620123/evening-news")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для GMA Network")
	}
	payload := []byte(`{"id":"620123","title":"24 Oras Evening News","duration":900,"thumbnail":"https://gma.ph/t.jpg","hls_url":"https://cdn.gmanetwork.com/620123.m3u8"}`)
	info, err := ParseVideoJSON(payload, "620123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "24 Oras Evening News" || info.Duration != 900 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
