package tubitv

import (
	"net/url"
	"testing"
)

func TestTubiTVParseContentJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tubitv.com/movies/512345/classic-noir")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tubitv.com/movies/<id>/...")
	}
	raw := []byte(`{"id":"512345","title":"Classic Noir","duration":5400,"video_resources":[{"manifest":{"url":"https://cloudfront.tubitv.com/512345/master.m3u8"},"type":"hlsv6"}]}`)
	info, err := ParseContentJSON(raw, "512345", u.String())
	if err != nil {
		t.Fatalf("ParseContentJSON: %v", err)
	}
	if info.Title != "Classic Noir" || info.Duration != 5400 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
