package ciscowebex

import (
	"net/url"
	"testing"
)

func TestCiscoWebexAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://acme.webex.com/recordingservice/sites/acme/recording/playback/abcdef1234567890")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Webex")
	}
	payload := []byte(`{"recordName":"Q2 All Hands","hostName":"Alice","duration":2700000,"fallbackPlaySrc":"https://cdn.webex.com/rec.m3u8"}`)
	info, err := ParseStreamJSON(payload, "abcdef1234567890", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Q2 All Hands" || info.Duration != 2700 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
