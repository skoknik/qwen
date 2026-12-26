package hgtv

import (
	"net/url"
	"testing"
)

func TestHGTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.hgtv.com/videos/tiny-house-tour-0264812")
	if !e.Accept(u) {
		t.Fatal("expected HGTV URL to be accepted")
	}
	raw := []byte(`{"channels":[{"videos":[{"nlvid":"0264812","title":"Tiny House Tour","length":320,"releaseUrl":"https://cdn.hgtv.com/0264812/master.m3u8"}]}]}`)
	info, err := ParseConfigJSON(raw, u.String())
	if err != nil {
		t.Fatalf("ParseConfigJSON error: %v", err)
	}
	if info.ID != "0264812" || info.Title != "Tiny House Tour" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
