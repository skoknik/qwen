package fptplay

import (
	"net/url"
	"testing"
)

func TestFPTPlayAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://fptplay.vn/xem-video/phim-hanh-dong-652a1b")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"data":{"title":"Phim Hành Động","description":"Vietnamese VOD","duration":3600,"thumb":"https://cdn.fptplay.net/t.jpg","url":"https://cdn.fptplay.net/652a1b.m3u8"}}`
	info, err := ParseVODJSON(raw, "phim-hanh-dong-652a1b", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Phim Hành Động" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
