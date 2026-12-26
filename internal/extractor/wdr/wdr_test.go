package wdr

import (
	"net/url"
	"testing"
)

func TestWDRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www1.wdr.de/mediathek/video/sendungen/quarks/video-klima-100.html")
	if !e.Accept(u) {
		t.Fatal("expected WDR URL to be accepted")
	}
	raw := []byte(`$mediaObject.jsonpHelper.storeAndPlay({"trackerData":{"trackerClipTitle":"Quarks Klima","trackerClipDuration":2650},"mediaResource":{"dflt":{"videoURL":"//wdradaptiv-vh.akamaihd.net/i/quarks/master.m3u8"}}});`)
	info, err := ParseMediaObjJSON(raw, "video-klima-100", u.String())
	if err != nil {
		t.Fatalf("ParseMediaObjJSON error: %v", err)
	}
	if info.Title != "Quarks Klima" || info.Formats[0].URL != "https://wdradaptiv-vh.akamaihd.net/i/quarks/master.m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
