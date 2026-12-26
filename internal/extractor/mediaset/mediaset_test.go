package mediaset

import (
	"net/url"
	"testing"
)

func TestMediasetParseFeedJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://mediasetinfinity.mediaset.it/video/tg5/edizione-ore-20_F312345678000101")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL mediasetinfinity.mediaset.it/..._F...")
	}
	raw := []byte(`{"entries":[{"title":"TG5 Ore 20","description":"Edizione serale","media":[{"publicUrl":"https://vod.mediaset.it/F312345678000101/master.m3u8","duration":2100}]}]}`)
	info, err := ParseFeedJSON(raw, "F312345678000101", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "TG5 Ore 20" || info.Duration != 2100 || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
