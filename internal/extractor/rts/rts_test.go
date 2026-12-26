package rts

import (
	"net/url"
	"testing"
)

func TestRTSAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.rts.ch/info/suisse/14289102-actualites.html")
	if !e.Accept(u) {
		t.Fatal("expected RTS URL to be accepted")
	}
	raw := []byte(`{"id":14289102,"title":"19h30","intro":"Journal","duration":1840,"preview_image_url":"https://www.rts.ch/img.jpg","streams":{"hls":"https://rts-vod.akamaized.net/14289102/master.m3u8"}}`)
	info, err := ParseMediaJSON(raw, "14289102", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "19h30" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
