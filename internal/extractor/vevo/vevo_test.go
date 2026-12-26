package vevo

import (
	"net/url"
	"testing"
)

func TestVevoParseVideoJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.vevo.com/watch/daft-punk/get-lucky/USSM21300682")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL vevo.com/watch/.../<ISRC>")
	}
	raw := []byte(`{"isrc":"USSM21300682","title":"Get Lucky","duration":248000,"artists":[{"name":"Daft Punk"}],"streams":[{"url":"https://hls.vevo.com/USSM21300682/master.m3u8","format":"hls"}]}`)
	info, err := ParseVideoJSON(raw, "USSM21300682", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON: %v", err)
	}
	if info.Title != "Get Lucky" || info.Artist != "Daft Punk" || info.Duration != 248 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
