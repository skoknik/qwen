package sevenplus

import (
	"net/url"
	"testing"
)

func TestSevenPlusParsePlaybackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://7plus.com.au/7news?episode-id=SEVN25-075")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL 7plus.com.au/...?episode-id=...")
	}
	raw := []byte(`{"media":{"name":"7NEWS Sydney","duration":3600000,"sources":[{"src":"https://cdn.7plus.com.au/SEVN25-075/master.m3u8","type":"application/x-mpegURL"}]}}`)
	info, err := ParsePlaybackJSON(raw, "SEVN25-075", u.String())
	if err != nil {
		t.Fatalf("ParsePlaybackJSON: %v", err)
	}
	if info.Title != "7NEWS Sydney" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
