package trtworld

import (
	"net/url"
	"testing"
)

func TestTRTWorldAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.trtworld.com/video/news-videos/global-summit-18234567")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"18234567","title":"Global Summit","description":"Coverage","duration":310,"mainImageUrl":"https://cdn.trtworld.com/i.jpg","videoUrl":"https://cdn.trtworld.com/18234567.m3u8"}`)
	info, err := ParseVideoJSON(raw, "18234567", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Global Summit" || info.Duration != 310 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
