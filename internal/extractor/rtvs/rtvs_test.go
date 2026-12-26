package rtvs

import (
	"net/url"
	"testing"
)

func TestRTVSAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.rtvs.sk/televizia/archiv/14045/398211")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"clip":{"title":"Správy RTVS","description":"Hlavné správy","length":2100,"image":"https://img.rtvs.sk/p.jpg","sources":[{"src":"https://cdn.rtvs.sk/398211.m3u8","type":"application/x-mpegURL"}]}}`
	info, err := ParseArchiveJSON(raw, "398211", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Správy RTVS" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
