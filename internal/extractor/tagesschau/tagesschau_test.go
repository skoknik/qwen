package tagesschau

import (
	"net/url"
	"testing"
)

func TestTagesschauAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tagesschau.de/multimedia/video/video-1345678.html")
	if !e.Accept(u) {
		t.Fatal("expected Tagesschau URL to be accepted")
	}
	raw := []byte(`{"headline":"tagesschau 20:00 Uhr","duration":900,"streams":{"adaptivestreaming":"https://tagesschau.akamaized.net/hls/1345678/master.m3u8","h264xl":"https://media.tagesschau.de/video/1345678.h264xl.mp4"}}`)
	info, err := ParseMediaJSON(raw, "1345678", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "tagesschau 20:00 Uhr" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
