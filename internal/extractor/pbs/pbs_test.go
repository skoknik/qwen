package pbs

import (
	"net/url"
	"testing"
)

func TestPBSParsePlayerHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.pbs.org/video/nova-black-hole-apocalypse-3004123456/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL pbs.org/video/...")
	}
	htmlDoc := `<html><script>window.videoBridge = {"id":"3004123456","title":"Black Hole Apocalypse","program":"NOVA","duration":3240,"encodings":["https://urs.pbs.org/redirect/abc123/master.m3u8"]};</script></html>`
	info, err := ParsePlayerHTML(htmlDoc, "3004123456", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerHTML: %v", err)
	}
	if info.Title != "Black Hole Apocalypse" || info.Series != "NOVA" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
