package mdr

import (
	"net/url"
	"testing"
)

func TestMDRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mdr.de/nachrichten/video-812345.html")
	if !e.Accept(u) {
		t.Fatal("expected MDR URL to be accepted")
	}
	raw := []byte(`<avDocument><title>MDR Aktuell</title><assets><asset><profileName>HD</profileName><progressiveDownloadUrl>https://cdn.mdr.de/812345_hd.mp4</progressiveDownloadUrl><frameWidth>1280</frameWidth><frameHeight>720</frameHeight></asset></assets></avDocument>`)
	info, err := ParseAVXML(raw, "812345", u.String())
	if err != nil {
		t.Fatalf("ParseAVXML error: %v", err)
	}
	if info.Title != "MDR Aktuell" || info.Formats[0].Height != 720 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
