package mtv

import (
	"net/url"
	"testing"
)

func TestMTVParseFeedJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.mtv.com/video-clips/abc123def/vma-performance")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL mtv.com/video-clips/<id>/...")
	}
	raw := []byte(`{"feed":{"title":"VMA Live Performance","items":[{"title":"VMA","duration":245.5,"mediaUrl":"https://mtv-vod.akamaized.net/abc123def/master.m3u8"}]}}`)
	info, err := ParseFeedJSON(raw, "abc123def", u.String())
	if err != nil {
		t.Fatalf("ParseFeedJSON: %v", err)
	}
	if info.Title != "VMA Live Performance" || info.Duration != 245 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
