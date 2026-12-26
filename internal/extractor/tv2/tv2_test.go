package tv2

import (
	"net/url"
	"testing"
)

func TestTV2ParsePlayJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.tv2.no/v/1987654/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tv2.no/v/1987654/")
	}
	raw := []byte(`{"playback":{"title":"Nyhetene 21","duration":1800,"items":[{"url":"https://cdn.tv2.no/1987654/master.m3u8","mediaFormat":"hls"}]}}`)
	info, err := ParsePlayJSON(raw, "1987654", u.String())
	if err != nil {
		t.Fatalf("ParsePlayJSON: %v", err)
	}
	if info.Title != "Nyhetene 21" || info.Duration != 1800 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
