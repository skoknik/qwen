package nhk

import (
	"net/url"
	"testing"
)

func TestNHKParseVod(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www3.nhk.or.jp/nhkworld/en/ondemand/video/2032300/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nhk.or.jp/nhkworld/en/ondemand/video/...")
	}
	raw := []byte(`{"data":{"episodes":[{"vod_id":"2032300","title_clean":"Japanology Plus","movie_duration":1680,"hls":"https://nhkworld.akamaized.net/2032300.m3u8"}]}}`)
	info, err := ParseVodJSON(raw, "2032300", u.String())
	if err != nil {
		t.Fatalf("ParseVodJSON: %v", err)
	}
	if info.Title != "Japanology Plus" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
