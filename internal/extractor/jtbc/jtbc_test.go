package jtbc

import (
	"net/url"
	"testing"
)

func TestJTBCAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tv.jtbc.co.kr/clip/VO10823456")
	if !e.Accept(u) {
		t.Fatal("expected JTBC URL to be accepted")
	}
	raw := []byte(`{"vodId":"VO10823456","title":"JTBC Highlight","duration":210,"programTitle":"Knowing Bros","streams":[{"quality":"1080p","url":"https://cdn.jtbc.co.kr/VO10823456.m3u8","type":"hls"}]}`)
	info, err := ParseVodJSON(raw, "VO10823456", u.String())
	if err != nil {
		t.Fatalf("ParseVodJSON error: %v", err)
	}
	if info.Title != "JTBC Highlight" || info.Series != "Knowing Bros" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
